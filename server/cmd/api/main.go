package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"nonlegacy-garment-3d/server/internal/ai"
	"nonlegacy-garment-3d/server/internal/config"
	"nonlegacy-garment-3d/server/internal/database"
	"nonlegacy-garment-3d/server/internal/model"
	"nonlegacy-garment-3d/server/internal/portable"
	"nonlegacy-garment-3d/server/internal/router"
	"nonlegacy-garment-3d/server/internal/tts"
	"nonlegacy-garment-3d/server/seed"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	seed := flag.Bool("seed", false, "插入种子数据")
	ingest := flag.Bool("ingest", false, "强制重建 AI 知识库")
	openBrowser := flag.Bool("open", portable.Enabled, "启动后打开浏览器（单文件版）")
	flag.Parse()
	if err := portable.Prepare(); err != nil {
		log.Fatalf("运行资源初始化失败: %v", err)
	}

	// 加载配置
	cfg := config.Load()

	// 确保目录存在
	os.MkdirAll(filepath.Dir(cfg.DBPath), 0755)
	os.MkdirAll(cfg.UploadDir, 0755)
	os.MkdirAll("reports", 0755)

	// 初始化数据库
	db, err := database.NewSQLiteDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	// 运行迁移
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	if portable.Enabled {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM garments").Scan(&count); err != nil {
			log.Fatalf("读取馆藏状态失败: %v", err)
		}
		if count == 0 {
			if err := portable.Seed(db); err != nil {
				log.Fatalf("初始化馆藏失败: %v", err)
			}
		}
	}

	// 初始化 Store
	garmentStore := model.NewGarmentStore(db)
	modelStore := model.NewModelStore(db)
	userStore := model.NewUserStore(db)
	favoriteStore := model.NewFavoriteStore(db)
	dailyPickStore := model.NewDailyPickStore(db)
	submissionStore := model.NewSubmissionStore(db)
	commentStore := model.NewCommentStore(db)
	annotationStore := model.NewAnnotationStore(db)
	quizStore := model.NewQuizStore(db)

	if !portable.Enabled {
		if *seed {
			seedData(db, userStore, garmentStore, dailyPickStore, cfg)
		}
		if err := linkCatalogModels(db); err != nil {
			log.Fatalf("关联馆藏模型失败: %v", err)
		}
	}

	// 初始化 AI 导览（知识库为空或 -ingest 时重建索引）
	aiService := ai.NewService(cfg, db, garmentStore, annotationStore, "knowledge/articles")
	initCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	if err := aiService.Init(initCtx, *ingest); err != nil {
		log.Printf("[AI] 初始化失败，普通浏览仍可用: %v", err)
	}
	cancel()

	// 自然语音讲解（Qwen-TTS，按文本哈希缓存到本地）
	ttsService := tts.NewService(cfg, garmentStore, annotationStore)

	// 设置路由
	r := router.SetupRouter(db, garmentStore, modelStore, userStore, favoriteStore, dailyPickStore, submissionStore, commentStore, annotationStore, quizStore, aiService, ttsService, cfg)
	portable.Mount(r)
	if portable.Enabled {
		if err := portable.Run(r, cfg, *openBrowser); err != nil {
			log.Fatalf("网站启动失败: %v", err)
		}
		return
	}

	// 启动服务器
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("[Server] 非遗华裳 API 启动于 http://localhost%s", addr)
	log.Printf("[Server] 环境: %s", cfg.AppEnv)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func seedData(
	db *sql.DB,
	userStore *model.UserStore,
	garmentStore *model.GarmentStore,
	dailyPickStore *model.DailyPickStore,
	cfg *config.Config,
) {
	log.Println("[Seed] 开始插入种子数据...")

	garments, err := seed.Catalog()
	if err != nil {
		log.Fatalf("[Seed] 读取馆藏失败: %v", err)
	}

	// 清理已有数据，支持重复运行 -seed（保留 users 表）
	db.Exec("DELETE FROM daily_picks")
	db.Exec("DELETE FROM favorites")
	db.Exec("DELETE FROM models")
	db.Exec("DELETE FROM garments")
	// 模型行已清空，同步清掉旧的模型文件目录（保留 submissions 图片目录），
	// 避免重复 -seed 时按新自增 ID 不断生成孤儿目录
	if entries, err := os.ReadDir(cfg.UploadDir); err == nil {
		for _, e := range entries {
			if e.IsDir() && e.Name() != "submissions" {
				os.RemoveAll(filepath.Join(cfg.UploadDir, e.Name()))
			}
		}
	}
	log.Println("[Seed] 已清理旧种子数据")

	// 创建管理员用户
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin, err := userStore.Create("admin", "admin@nonlegacy.cn", string(adminHash))
	if err == nil {
		// 手动更新 role 为 admin
		db.Exec("UPDATE users SET role = 'admin' WHERE id = ?", admin.ID)
		log.Printf("[Seed] 管理员用户创建成功 (ID: %d, 密码: admin123)", admin.ID)
	} else {
		log.Printf("[Seed] 管理员用户可能已存在: %v", err)
		// 确保已有 admin 用户也具有管理员角色
		db.Exec("UPDATE users SET role = 'admin' WHERE username = 'admin'")
	}

	// 创建普通用户
	userHash, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	if _, err := userStore.Create("user", "user@nonlegacy.cn", string(userHash)); err == nil {
		log.Println("[Seed] 普通用户创建成功 (用户名: user, 密码: user123)")
	}

	for index, exhibit := range garments {
		id, err := garmentStore.Create(&exhibit.Garment)
		if err != nil {
			log.Fatalf("[Seed] 创建服饰 %s 失败: %v", exhibit.Name, err)
		}
		if index == 0 {
			dailyPickStore.Save(id, "2026-07-06", nil)
		}
	}

	seedAnnotations(db)
	log.Println("[Seed] 种子数据插入完成")
}

func linkCatalogModels(db *sql.DB) error {
	catalog, err := seed.Catalog()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, exhibit := range catalog {
		var id int64
		var linked bool
		err := tx.QueryRow(`SELECT id, model_id IS NOT NULL OR COALESCE(model_url, '') != ''
			OR EXISTS (SELECT 1 FROM models WHERE garment_id = garments.id)
			FROM garments WHERE name = ? AND description = ?
			AND NOT EXISTS (SELECT 1 FROM data_migrations WHERE name = 'catalog_model_' || garments.id)`,
			exhibit.Name, exhibit.Description).Scan(&id, &linked)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return err
		}
		if !linked {
			path := filepath.Join("..", "client", "public", "models", exhibit.ModelFile)
			info, err := os.Stat(path)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			result, err := tx.Exec(`INSERT INTO models (filename, original_name, file_size, file_path, garment_id)
				VALUES (?, ?, ?, ?, ?)`, exhibit.ModelFile, exhibit.ModelFile, info.Size(), path, id)
			if err != nil {
				return err
			}
			modelID, err := result.LastInsertId()
			if err != nil {
				return err
			}
			if _, err := tx.Exec("UPDATE garments SET model_id = ? WHERE id = ?", modelID, id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("INSERT INTO data_migrations (name) VALUES (?)", fmt.Sprintf("catalog_model_%d", id)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// seedAnnotations 优先读取 server/seed/annotations.json（40 件馆藏、119 个热点），
// 文件缺失时退回 3 件示例服饰的演示热点。
func seedAnnotations(db *sql.DB) {
	if seedAnnotationsFromFile(db) {
		return
	}

	type demoPoint struct {
		Garment string
		Title   string
		Content string
		X, Y, Z float64
	}
	demos := []demoPoint{
		{Garment: "苗族百褶裙", Title: "百褶工艺", X: 0, Y: 0.2332, Z: 0.1621,
			Content: "百褶裙的裙褶多达数百道，象征苗族祖先迁徙途中翻越的山川，每一道褶皱都是一段迁徙的记忆。"},
		{Garment: "苗族百褶裙", Title: "蜡染底纹", X: 0, Y: -0.0466, Z: 0.2285,
			Content: "以铜刀蘸熔蜡绘于布面，经蓝靛浸染后脱蜡显花，几何纹代表星空与大地，蓝白相间清雅古朴。"},
		{Garment: "苗族百褶裙", Title: "裙摆刺绣", X: 0, Y: -0.3731, Z: 0.2673,
			Content: "花卉纹绣于裙摆之上，寓意生命繁衍，与蜡染底纹相映成趣，是蜡染与刺绣双重工艺的结晶。"},

		{Garment: "苏绣旗袍", Title: "立领盘扣", X: 0, Y: 0.4137, Z: 0.063,
			Content: "传统旗袍立领配手工盘扣，一扣一结皆为心思，勾勒出东方女性的端庄与含蓄。"},
		{Garment: "苏绣旗袍", Title: "花鸟绣面", X: 0, Y: 0.0591, Z: 0.0698,
			Content: "苏绣以「细、雅、洁」著称，花鸟纹样针法细腻、劈丝如发，色彩层次丰富，是中国四大名绣之首的代表。"},
		{Garment: "苏绣旗袍", Title: "旗袍下摆", X: 0, Y: -0.3546, Z: 0.0551,
			Content: "下摆与侧衩处以手工滚边收口，行走间开衩微露，尽显江南水乡的柔美线条。"},

		{Garment: "藏族氆氇袍", Title: "氆氇织造", X: 0, Y: 0.3099, Z: 0.0301,
			Content: "氆氇是藏族最具代表性的手工织品，以羊毛捻线织造，厚实保暖，适应高原多变的气候。"},
		{Garment: "藏族氆氇袍", Title: "几何条纹", X: 0, Y: -0.0516, Z: 0.0563,
			Content: "袍身织入规整的几何条纹，色彩沉稳对比鲜明，体现藏族人民对秩序与自然的审美表达。"},
		{Garment: "藏族氆氇袍", Title: "下摆镶边", X: 0, Y: -0.3615, Z: 0.0519,
			Content: "袍身宽大便于骑马劳作，下摆以同料镶边收束，整体庄重古朴，是高原生活智慧的缩影。"},
	}

	for i, d := range demos {
		var garmentID int64
		err := db.QueryRow(`SELECT id FROM garments WHERE name = ? LIMIT 1`, d.Garment).Scan(&garmentID)
		if err != nil {
			log.Printf("[Seed] 热点标注跳过 '%s': 服饰不存在", d.Garment)
			continue
		}
		_, err = db.Exec(
			`INSERT INTO annotations (garment_id, title, content, position_x, position_y, position_z, sort_order)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			garmentID, d.Title, d.Content, d.X, d.Y, d.Z, i%3,
		)
		if err != nil {
			log.Printf("[Seed] 热点标注 '%s - %s' 插入失败: %v", d.Garment, d.Title, err)
		} else {
			log.Printf("[Seed] 热点标注 '%s - %s' 插入成功", d.Garment, d.Title)
		}
	}
}

type seedAnnotation struct {
	GarmentName string  `json:"garment_name"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	PositionX   float64 `json:"position_x"`
	PositionY   float64 `json:"position_y"`
	PositionZ   float64 `json:"position_z"`
	SortOrder   int     `json:"sort_order"`
}

func seedAnnotationsFromFile(db *sql.DB) bool {
	paths := []string{
		filepath.Join("seed", "annotations.json"),
		filepath.Join("server", "seed", "annotations.json"),
	}
	var raw []byte
	var err error
	for _, path := range paths {
		raw, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	if err != nil {
		return false
	}
	var annotations []seedAnnotation
	if err := json.Unmarshal(raw, &annotations); err != nil {
		log.Printf("[Seed] 读取 annotations.json 失败: %v", err)
		return false
	}
	inserted := 0
	for _, a := range annotations {
		var garmentID int64
		if err := db.QueryRow(`SELECT id FROM garments WHERE name = ? LIMIT 1`, a.GarmentName).Scan(&garmentID); err != nil {
			continue
		}
		if _, err := db.Exec(
			`INSERT INTO annotations (garment_id, title, content, position_x, position_y, position_z, sort_order)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			garmentID, a.Title, a.Content, a.PositionX, a.PositionY, a.PositionZ, a.SortOrder,
		); err != nil {
			log.Printf("[Seed] 热点标注 '%s - %s' 插入失败: %v", a.GarmentName, a.Title, err)
			continue
		}
		inserted++
	}
	log.Printf("[Seed] 已从 seed/annotations.json 插入 %d/%d 个热点标注", inserted, len(annotations))
	return inserted > 0
}
