package entity

import (
	"livebets/shared"
)

type ResponseGame struct {
	shared.GameData
	ParentId int64
}
