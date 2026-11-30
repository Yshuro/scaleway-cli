package serverless_sqldb

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	humanv2 "github.com/scaleway/scaleway-cli/v2/core/human/v2"
	serverless_sqldb "github.com/scaleway/scaleway-sdk-go/api/serverless_sqldb/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("sdb-sql").Groups = []string{"database"}

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[serverless_sqldb.DatabaseStatus]{
		serverless_sqldb.DatabaseStatusUnknownStatus: {Color: color.Faint},
		serverless_sqldb.DatabaseStatusError:         {Color: color.FgRed},
		serverless_sqldb.DatabaseStatusCreating:      {Color: color.FgBlue},
		serverless_sqldb.DatabaseStatusReady:         {Color: color.FgGreen},
		serverless_sqldb.DatabaseStatusDeleting:      {Color: color.FgBlue},
		serverless_sqldb.DatabaseStatusRestoring:     {Color: color.FgBlue},
		serverless_sqldb.DatabaseStatusLocked:        {Color: color.FgRed},
	})

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[serverless_sqldb.DatabaseBackupStatus]{
		serverless_sqldb.DatabaseBackupStatusUnknownStatus: {Color: color.Faint},
		serverless_sqldb.DatabaseBackupStatusError:         {Color: color.FgRed},
		serverless_sqldb.DatabaseBackupStatusReady:         {Color: color.FgGreen},
		serverless_sqldb.DatabaseBackupStatusLocked:        {Color: color.FgRed},
	})

	return cmds
}
