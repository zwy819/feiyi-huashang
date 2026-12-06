package ai

import (
	"context"
	"fmt"
	"strings"

	"nonlegacy-garment-3d/server/internal/model"
)

func isReconstructionQuestion(message string) bool {
	return containsAny(message, []string{"艺术化处理", "艺术化表现"}) ||
		strings.Contains(message, "复原") &&
			containsAny(message, []string{"依据", "参考", "资料", "根据", "推断", "简化", "细节"})
}

func (s *Service) reconstructionAnnotation(ctx context.Context, message string, garment *model.Garment, current *model.Annotation) (*model.Annotation, error) {
	if garment == nil {
		return current, nil
	}
	annotations, err := s.toolbox.GetAnnotations(ctx, garment.ID)
	if err != nil {
		return nil, err
	}
	var named *model.Annotation
	for i := range annotations {
		item := &annotations[i]
		if item.Title != "" && strings.Contains(message, item.Title) &&
			(named == nil || len(item.Title) > len(named.Title)) {
			named = item
		}
	}
	if named != nil {
		return named, nil
	}
	if current != nil && current.GarmentID == garment.ID {
		return current, nil
	}
	return nil, nil
}

func reconstructionSources(annotation *model.Annotation) []Source {
	note := annotation.Reconstruction
	return []Source{
		{
			ID: "S1", Type: "参考资料", Title: note.ReferenceTitle,
			URL: note.ReferenceURL, GarmentID: annotation.GarmentID,
			Snippet: "参考资料及适用范围：《" + note.ReferenceTitle + "》。" + note.ReferenceScope,
		},
		{
			ID: "S2", Type: "复原说明", Title: "复原说明 · " + annotation.Title,
			Publisher: "非遗华裳项目组", URL: fmt.Sprintf("/detail/%d?annotation=%d", annotation.GarmentID, annotation.ID),
			GarmentID: annotation.GarmentID, AnnotationID: annotation.ID,
			Snippet: "项目复原说明：" + note.Interpretation,
		},
	}
}
