package database

import (
	"database/sql"
	"log"
)

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		// 用户表
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			avatar_url TEXT DEFAULT '',
			role TEXT NOT NULL DEFAULT 'user',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// 服饰表
		`CREATE TABLE IF NOT EXISTS garments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			dynasty TEXT DEFAULT '',
			ethnic TEXT DEFAULT '',
			craft TEXT DEFAULT '',
			material TEXT DEFAULT '',
			pattern TEXT DEFAULT '',
			cultural_meaning TEXT DEFAULT '',
			province TEXT DEFAULT '',
			description TEXT DEFAULT '',
			image_url TEXT DEFAULT '',
			model_url TEXT DEFAULT '',
			model_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE SET NULL
		)`,

		// 3D模型文件表
		`CREATE TABLE IF NOT EXISTS models (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			filename TEXT NOT NULL,
			original_name TEXT NOT NULL,
			file_size INTEGER NOT NULL DEFAULT 0,
			mime_type TEXT NOT NULL DEFAULT 'model/gltf-binary',
			file_path TEXT NOT NULL DEFAULT '',
			garment_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (garment_id) REFERENCES garments(id) ON DELETE SET NULL
		)`,

		// 收藏表
		`CREATE TABLE IF NOT EXISTS favorites (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			garment_id INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, garment_id),
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (garment_id) REFERENCES garments(id) ON DELETE CASCADE
		)`,

		// 每日推荐表
		`CREATE TABLE IF NOT EXISTS daily_picks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			garment_id INTEGER NOT NULL,
			pick_date DATE UNIQUE NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (garment_id) REFERENCES garments(id) ON DELETE CASCADE
		)`,

		// 索引
		`CREATE INDEX IF NOT EXISTS idx_garments_dynasty ON garments(dynasty)`,
		`CREATE INDEX IF NOT EXISTS idx_garments_ethnic ON garments(ethnic)`,
		`CREATE INDEX IF NOT EXISTS idx_garments_craft ON garments(craft)`,
		`CREATE INDEX IF NOT EXISTS idx_garments_province ON garments(province)`,
		`CREATE INDEX IF NOT EXISTS idx_garments_model_id ON garments(model_id)`,
		`CREATE INDEX IF NOT EXISTS idx_models_garment_id ON models(garment_id)`,
		`CREATE INDEX IF NOT EXISTS idx_favorites_user_id ON favorites(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_favorites_garment_id ON favorites(garment_id)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_picks_date ON daily_picks(pick_date)`,

		// 用户图片投稿表
		`CREATE TABLE IF NOT EXISTS submissions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			image_filename TEXT NOT NULL,
			image_original_name TEXT NOT NULL,
			image_file_size INTEGER NOT NULL DEFAULT 0,
			image_mime_type TEXT NOT NULL DEFAULT 'image/png',
			image_file_path TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			dynasty TEXT DEFAULT '',
			ethnic TEXT DEFAULT '',
			craft TEXT DEFAULT '',
			material TEXT DEFAULT '',
			pattern TEXT DEFAULT '',
			cultural_meaning TEXT DEFAULT '',
			province TEXT DEFAULT '',
			description TEXT DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected','completed','retracted')),
			reject_reason TEXT DEFAULT '',
			admin_note TEXT DEFAULT '',
			created_garment_id INTEGER,
			created_model_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (created_garment_id) REFERENCES garments(id) ON DELETE SET NULL,
			FOREIGN KEY (created_model_id) REFERENCES models(id) ON DELETE SET NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_submissions_user_id ON submissions(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_submissions_status ON submissions(status)`,

		// 为已有数据库补加 retracted 状态支持（重建 submissions 表以更新 CHECK 约束）
		`CREATE TABLE IF NOT EXISTS submissions_v2 (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			image_filename TEXT NOT NULL,
			image_original_name TEXT NOT NULL,
			image_file_size INTEGER NOT NULL DEFAULT 0,
			image_mime_type TEXT NOT NULL DEFAULT 'image/png',
			image_file_path TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			dynasty TEXT DEFAULT '',
			ethnic TEXT DEFAULT '',
			craft TEXT DEFAULT '',
			material TEXT DEFAULT '',
			pattern TEXT DEFAULT '',
			cultural_meaning TEXT DEFAULT '',
			province TEXT DEFAULT '',
			description TEXT DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected','completed','retracted')),
			reject_reason TEXT DEFAULT '',
			admin_note TEXT DEFAULT '',
			created_garment_id INTEGER,
			created_model_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (created_garment_id) REFERENCES garments(id) ON DELETE SET NULL,
			FOREIGN KEY (created_model_id) REFERENCES models(id) ON DELETE SET NULL
		)`,
		`INSERT OR IGNORE INTO submissions_v2 SELECT * FROM submissions`,
		`DROP TABLE IF EXISTS submissions`,
		`ALTER TABLE submissions_v2 RENAME TO submissions`,
		`CREATE INDEX IF NOT EXISTS idx_submissions_user_id ON submissions(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_submissions_status ON submissions(status)`,

		// 服饰评论表
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			garment_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected')),
			reject_reason TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (garment_id) REFERENCES garments(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_comments_garment_id ON comments(garment_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comments_user_id ON comments(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comments_status ON comments(status)`,
		`CREATE TABLE IF NOT EXISTS comment_moderation_settings (
			id INTEGER PRIMARY KEY CHECK(id = 1),
			laya_enabled INTEGER NOT NULL CHECK(laya_enabled IN (0, 1))
		)`,
		`INSERT INTO comment_moderation_settings (id, laya_enabled) VALUES (1, 0)
			ON CONFLICT(id) DO NOTHING`,

		// 服饰热点标注表（3D 模型上的纹样/工艺讲解点，坐标为展示场景世界坐标）
		`CREATE TABLE IF NOT EXISTS annotations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			garment_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			position_x REAL NOT NULL DEFAULT 0,
			position_y REAL NOT NULL DEFAULT 0,
			position_z REAL NOT NULL DEFAULT 0,
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (garment_id) REFERENCES garments(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_annotations_garment_id ON annotations(garment_id)`,

		// 评论点赞表
		`CREATE TABLE IF NOT EXISTS comment_likes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			comment_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(comment_id, user_id),
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_comment_likes_comment_id ON comment_likes(comment_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comment_likes_user_id ON comment_likes(user_id)`,

		// 问答小游戏答题记录表
		`CREATE TABLE IF NOT EXISTS quiz_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			score INTEGER NOT NULL DEFAULT 0,
			total INTEGER NOT NULL DEFAULT 0,
			correct_count INTEGER NOT NULL DEFAULT 0,
			duration_seconds INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_quiz_records_user_id ON quiz_records(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_quiz_records_score ON quiz_records(score)`,

		// ===== AI 导览：知识库、检索块、用量与反馈 =====
		// 语料包含馆藏结构化记录、3D 热点讲解和带来源的工艺/民族短文。
		`CREATE TABLE IF NOT EXISTS knowledge_documents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			doc_key TEXT UNIQUE NOT NULL,
			title TEXT NOT NULL,
			source_type TEXT NOT NULL DEFAULT 'article',
			source_url TEXT DEFAULT '',
			publisher TEXT DEFAULT '',
			license TEXT DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			checksum TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','archived')),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_knowledge_documents_type ON knowledge_documents(source_type)`,
		`CREATE INDEX IF NOT EXISTS idx_knowledge_documents_status ON knowledge_documents(status)`,

		`CREATE TABLE IF NOT EXISTS knowledge_chunks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			document_id INTEGER NOT NULL,
			chunk_index INTEGER NOT NULL,
			content TEXT NOT NULL,
			token_count INTEGER NOT NULL DEFAULT 0,
			embedding TEXT DEFAULT '',
			embedding_model TEXT DEFAULT '',
			metadata_json TEXT DEFAULT '{}',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(document_id, chunk_index),
			FOREIGN KEY (document_id) REFERENCES knowledge_documents(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_knowledge_chunks_document_id ON knowledge_chunks(document_id)`,

		`CREATE TABLE IF NOT EXISTS ai_usage (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_hash TEXT NOT NULL DEFAULT '',
			message_id TEXT,
			endpoint TEXT NOT NULL DEFAULT 'chat',
			model TEXT NOT NULL DEFAULT '',
			prompt_tokens INTEGER NOT NULL DEFAULT 0,
			completion_tokens INTEGER NOT NULL DEFAULT 0,
			latency_ms INTEGER NOT NULL DEFAULT 0,
			tool_calls INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'ok',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_usage_created_at ON ai_usage(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_usage_session_hash ON ai_usage(session_hash)`,

		`CREATE TABLE IF NOT EXISTS ai_feedback (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			message_id TEXT NOT NULL,
			rating INTEGER NOT NULL CHECK(rating IN (-1,1)),
			reason TEXT DEFAULT '',
			model TEXT DEFAULT '',
			retrieval_version TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_feedback_message_id ON ai_feedback(message_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_feedback_created_at ON ai_feedback(created_at)`,
		`CREATE TABLE IF NOT EXISTS data_migrations (name TEXT PRIMARY KEY)`,
	}

	for i, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return err
		}
		log.Printf("[Migrate] 迁移 %d/%d 完成", i+1, len(migrations))
	}

	// 旧库缺少回复编号。反馈按编号关联实际生成模型，历史用量允许为空。
	var hasMessageID bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('ai_usage') WHERE name='message_id')").Scan(&hasMessageID); err != nil {
		return err
	}
	if !hasMessageID {
		if _, err := db.Exec("ALTER TABLE ai_usage ADD COLUMN message_id TEXT"); err != nil {
			return err
		}
	}
	if _, err := db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_usage_message_id ON ai_usage(message_id) WHERE message_id IS NOT NULL"); err != nil {
		return err
	}

	if err := backfillGarmentCovers(db); err != nil {
		return err
	}

	log.Println("[Migrate] 所有迁移执行完毕")
	return nil
}
