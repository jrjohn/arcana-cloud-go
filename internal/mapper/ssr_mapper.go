package mapper

import (
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
)

// ToRenderResponse maps a server-side render result to its response.
func ToRenderResponse(result *service.SSRRenderResult) response.RenderResponse {
	return response.RenderResponse{
		HTML:       result.HTML,
		CSS:        result.CSS,
		Scripts:    result.Scripts,
		State:      result.State,
		RenderTime: result.RenderTime.Milliseconds(),
		Cached:     result.Cached,
	}
}
