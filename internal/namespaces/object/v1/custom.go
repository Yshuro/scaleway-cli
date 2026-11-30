package object

import (
	"reflect"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/scaleway/scaleway-cli/v2/core"
	humanv2 "github.com/scaleway/scaleway-cli/v2/core/human/v2"
)

func GetCommands() *core.Commands {
	cmds := core.NewCommands()

	if cmdObjectRoot := objectRoot(); cmdObjectRoot != nil {
		cmds.Add(cmdObjectRoot)
	}
	if cmdObjectConfig := objectConfig(); cmdObjectConfig != nil {
		cmds.Add(cmdObjectConfig)
	}
	if cmdObjectBucket := objectBucket(); cmdObjectBucket != nil {
		cmds.Add(cmdObjectBucket)
	}
	if cmdObjectBucketLifecycle := objectBucketLifecycle(); cmdObjectBucketLifecycle != nil {
		cmds.Add(cmdObjectBucketLifecycle)
	}
	if cmdObjectBucketCors := objectBucketCors(); cmdObjectBucketCors != nil {
		cmds.Add(cmdObjectBucketCors)
	}
	if cmdBucketCreate := bucketCreateCommand(); cmdBucketCreate != nil {
		cmds.Add(cmdBucketCreate)
	}
	if cmdBucketDelete := bucketDeleteCommand(); cmdBucketDelete != nil {
		cmds.Add(cmdBucketDelete)
	}
	if cmdBucketGet := bucketGetCommand(); cmdBucketGet != nil {
		cmds.Add(cmdBucketGet)
	}
	if cmdBucketList := bucketListCommand(); cmdBucketList != nil {
		cmds.Add(cmdBucketList)
	}
	if cmdBucketUpdate := bucketUpdateCommand(); cmdBucketUpdate != nil {
		cmds.Add(cmdBucketUpdate)
	}
	if cmdConfigGet := configGetCommand(); cmdConfigGet != nil {
		cmds.Add(cmdConfigGet)
	}
	if cmdConfigInstall := configInstallCommand(); cmdConfigInstall != nil {
		cmds.Add(cmdConfigInstall)
	}
	if cmdLifecycleCreate := lifecycleCreateCommand(); cmdLifecycleCreate != nil {
		cmds.Add(cmdLifecycleCreate)
	}
	if cmdLifecycleDelete := lifecycleDeleteCommand(); cmdLifecycleDelete != nil {
		cmds.Add(cmdLifecycleDelete)
	}
	if cmdLifecycleGet := lifecycleGetCommand(); cmdLifecycleGet != nil {
		cmds.Add(cmdLifecycleGet)
	}
	if cmdBucketCorsCreate := bucketCorsCreateCommand(); cmdBucketCorsCreate != nil {
		cmds.Add(cmdBucketCorsCreate)
	}
	if cmdBucketCorsDelete := bucketCorsDeleteCommand(); cmdBucketCorsDelete != nil {
		cmds.Add(cmdBucketCorsDelete)
	}
	if cmdBucketCorsGet := bucketCorsGetCommand(); cmdBucketCorsGet != nil {
		cmds.Add(cmdBucketCorsGet)
	}
	if cmdObjectBucketPolicy := objectBucketPolicy(); cmdObjectBucketPolicy != nil {
		cmds.Add(cmdObjectBucketPolicy)
	}
	if cmdBucketPolicyCreate := bucketPolicyCreateCommand(); cmdBucketPolicyCreate != nil {
		cmds.Add(cmdBucketPolicyCreate)
	}
	if cmdBucketPolicyDelete := bucketPolicyDeleteCommand(); cmdBucketPolicyDelete != nil {
		cmds.Add(cmdBucketPolicyDelete)
	}
	if cmdBucketPolicyGet := bucketPolicyGetCommand(); cmdBucketPolicyGet != nil {
		cmds.Add(cmdBucketPolicyGet)
	}

	cmds.Add(bucketCockpitCommand())

	humanv2.RegisterLayout(reflect.TypeFor[BucketResponse](), humanv2.Layout{
		Sections: []humanv2.Section{
			{Path: "SuccessResult", Main: true},
			{Path: "BucketInfo", Title: "Bucket"},
			{Path: "BucketInfo.Tags", Omittable: true, Title: "Tags"},
			{Path: "BucketInfo.ACL", Omittable: true, Title: "Acl"},
		},
	})

	humanv2.RegisterLayout(reflect.TypeFor[BucketGetResult](), humanv2.Layout{
		Sections: []humanv2.Section{
			{Path: "Tags", Omittable: true, Title: "Tags"},
			{Path: "ACL", Omittable: true, Title: "Acl"},
		},
	})

	humanv2.RegisterLayout(reflect.TypeFor[[]types.Bucket](), humanv2.Layout{
		Sections: []humanv2.Section{
			{Main: true, Fields: []humanv2.Field{
				{Path: "Name", Label: "Name"},
				{Path: "CreationDate", Label: "Creation Date"},
			}},
		},
	})

	return cmds
}
