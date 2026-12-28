// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package forgejo_migrations

import (
	"fmt"

	"forgejo.org/modules/setting"

	"code.forgejo.org/xorm/xorm"
)

func init() {
	registerMigration(&Migration{
		Description: "restore LONGTEXT for issue and comment content",
		Upgrade:     gitlgbtRestoreLongtextColumns,
	})
}

func gitlgbtRestoreLongtextColumns(x *xorm.Engine) error {
	if !setting.Database.Type.IsMySQL() {
		return nil
	}

	for _, column := range []struct{ table, name string }{
		{"issue", "content"},
		{"comment", "content"},
		{"comment", "patch"},
		{"issue_content_history", "content_text"},
	} {
		var dataType string
		_, err := x.SQL("SELECT DATA_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?",
			column.table, column.name).Get(&dataType)
		if err != nil {
			return fmt.Errorf("unable to get type of %s.%s: %w", column.table, column.name, err)
		}
		if dataType == "longtext" {
			continue
		}
		if _, err := x.Exec(fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `%s` LONGTEXT", column.table, column.name)); err != nil {
			return fmt.Errorf("unable to change type of %s.%s: %w", column.table, column.name, err)
		}
	}
	return nil
}
