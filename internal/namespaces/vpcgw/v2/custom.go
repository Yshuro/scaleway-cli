package vpcgw

import (
	"reflect"

	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	humanv2 "github.com/scaleway/scaleway-cli/v2/core/human/v2"
	"github.com/scaleway/scaleway-sdk-go/api/vpcgw/v2"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()
	for _, cmd := range cmds.GetAll() {
		if cmd.Verb != "" {
			cmd.Aliases = append(cmd.Aliases, cmd.Verb+"-v2")
		}
	}

	cmds.MustFind("vpc-gw").Groups = []string{"network"}

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[vpcgw.GatewayNetworkStatus]{
		vpcgw.GatewayNetworkStatusAttaching:     {Color: color.FgBlue},
		vpcgw.GatewayNetworkStatusConfiguring:   {Color: color.FgBlue},
		vpcgw.GatewayNetworkStatusCreated:       {Color: color.FgGreen},
		vpcgw.GatewayNetworkStatusDetaching:     {Color: color.FgBlue},
		vpcgw.GatewayNetworkStatusReady:         {Color: color.FgGreen},
		vpcgw.GatewayNetworkStatusUnknownStatus: {Color: color.Faint},
	})

	humanv2.RegisterEnumFormat(humanv2.EnumFormats[vpcgw.GatewayStatus]{
		vpcgw.GatewayStatusUnknownStatus: {Color: color.Faint},
		vpcgw.GatewayStatusAllocating:    {Color: color.FgBlue},
		vpcgw.GatewayStatusConfiguring:   {Color: color.FgBlue},
		vpcgw.GatewayStatusDeleting:      {Color: color.FgBlue},
		vpcgw.GatewayStatusFailed:        {Color: color.FgRed},
		vpcgw.GatewayStatusRunning:       {Color: color.FgGreen},
		vpcgw.GatewayStatusStopped:       {Color: color.FgRed},
		vpcgw.GatewayStatusLocked:        {Color: color.FgRed},
		vpcgw.GatewayStatusStopping:      {Color: color.FgBlue},
	})

	humanv2.RegisterLayout(reflect.TypeFor[vpcgw.Gateway](), humanv2.Layout{
		Sections: []humanv2.Section{
			{Path: "IPv4", Title: "IPv4"},
			{Path: "GatewayNetworks", Title: "GatewayNetworks"},
		},
	})

	cmds.MustFind("vpc-gw", "gateway-type", "list").Override(vpcgwGatewayTypeListBuilder)
	cmds.MustFind("vpc-gw", "gateway", "create").Override(gatewayCreateBuilder)
	cmds.MustFind("vpc-gw", "gateway-network", "create").Override(gatewayNetworkCreateBuilder)
	cmds.MustFind("vpc-gw", "gateway-network", "delete").Override(gatewayNetworkDeleteBuilder)

	cmds.Merge(core.NewCommands(
		vpcgwPATRulesEditCommand(),
	))

	return cmds
}
