package dto

import (
	"time"

	"github.com/google/uuid"
)

type GetHistoryRequest struct {
	ItemID *uuid.UUID `form:"item_id"`
	From   *time.Time `form:"from" time_format:"2006-01-02"`
	To     *time.Time `form:"to" time_format:"2006-01-02"`
	Limit  int        `form:"limit,default=50" binding:"min=1,max=200"`
	Offset int        `form:"offset,default=0" binding:"min=0"`
}
