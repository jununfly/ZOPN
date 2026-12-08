package handler

import "github.com/jununfly/zopn/server/internal/attachmentpreview"

func (h *Handler) maxPreviewSizeBytes() int64 {
	return attachmentpreview.EffectiveMaxSizeBytes(h.cfg.MaxPreviewSizeBytes)
}
