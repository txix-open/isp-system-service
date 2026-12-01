// nolint:gochecknoinits,lll
package conf

import (
	"reflect"

	"github.com/txix-open/isp-kit/dbx"
	"github.com/txix-open/isp-kit/log"
	"github.com/txix-open/isp-kit/rc/schema"
	"github.com/txix-open/jsonschema"
)

func init() {
	schema.CustomGenerators.Register("logLevel", func(field reflect.StructField, t *jsonschema.Schema) {
		t.Type = "string"
		t.Enum = []any{"debug", "info", "error", "fatal"}
	})
}

type Remote struct {
	Database dbx.Config `schema:"Настройка базы данных"`
	Baseline Baseline   `schema:"Настройка baseline"`
	LogLevel log.Level  `schemaGen:"logLevel" schema:"Уровень логирования"`
}

type Baseline struct {
	InitialAdminUiToken string `schemaGen:"sensitive" schema:"Токен панели администратора, бессрочный токен admin UI, пустое значение отключает baseline"`
}
