package registry

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	humanv2 "github.com/scaleway/scaleway-cli/v2/core/human/v2"
	"github.com/scaleway/scaleway-sdk-go/api/registry/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("registry").Groups = []string{"container", "storage"}

	cmds.Merge(core.NewCommands(
		registryLoginCommand(),
		registryLogoutCommand(),
		registryDockerHelperGetCommand(),
		registryDockerHelperEraseCommand(),
		registryDockerHelperListCommand(),
		registryDockerHelperStoreCommand(),
		registryInstallDockerHelperCommand(),
	))

	cmds.MustFind("registry", "tag", "delete").Override(tagDeleteBuilder)
	cmds.MustFind("registry", "tag", "get").Override(tagGetBuilder)
	cmds.MustFind("registry", "tag", "list").Override(tagListBuilder)

	cmds.MustFind("registry", "image", "get").Override(imageGetBuilder)
	cmds.MustFind("registry", "image", "list").Override(imageListBuilder)

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[registry.NamespaceStatus]{
		registry.NamespaceStatusReady:    humanv2.EnumFormat{Color: color.FgGreen},
		registry.NamespaceStatusLocked:   humanv2.EnumFormat{Color: color.FgRed},
		registry.NamespaceStatusError:    humanv2.EnumFormat{Color: color.FgRed},
		registry.NamespaceStatusDeleting: humanv2.EnumFormat{Color: color.FgBlue},
	})

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[registry.ImageStatus]{
		registry.ImageStatusReady:    humanv2.EnumFormat{Color: color.FgGreen},
		registry.ImageStatusLocked:   humanv2.EnumFormat{Color: color.FgRed},
		registry.ImageStatusError:    humanv2.EnumFormat{Color: color.FgRed},
		registry.ImageStatusDeleting: humanv2.EnumFormat{Color: color.FgBlue},
	})

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[registry.TagStatus]{
		registry.TagStatusReady:    humanv2.EnumFormat{Color: color.FgGreen},
		registry.TagStatusLocked:   humanv2.EnumFormat{Color: color.FgRed},
		registry.TagStatusError:    humanv2.EnumFormat{Color: color.FgRed},
		registry.TagStatusDeleting: humanv2.EnumFormat{Color: color.FgBlue},
	})

	return cmds
}
