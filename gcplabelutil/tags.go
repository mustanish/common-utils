package gcplabelutil

type Tag string

var Tags = struct {
	AccountType        Tag
	Application        Tag
	ApplicationUuid    Tag
	AutopatcherEnabled Tag
	AutopatcherPlan    Tag
	BackupEnabled      Tag
	BackupPolicy       Tag
	BackupSetup        Tag
	BusinessFunction   Tag
	CfId               Tag
	ContactEmail       Tag
	CostCenter         Tag
	DeploymentName     Tag
	Environment        Tag
	IACFramework       Tag
	Name               Tag
	OwnerEmail         Tag
	PatchGroup         Tag
	Platform           Tag
	Purpose            Tag
	SupportedBy        Tag
	TerraformId        Tag
	TfcWsName          Tag
	GitlabRepo         Tag
	SscanningEnabled   Tag
	SecurityException  Tag
	CreatedByEmail     Tag
	ProjectIONumber    Tag
}{
	AccountType:        "accounttype",
	Application:        "application",
	ApplicationUuid:    "application_uuid",
	AutopatcherEnabled: "autopatcher_enabled",
	AutopatcherPlan:    "autopatcher_plan",
	BackupEnabled:      "backup_enabled",
	BackupPolicy:       "backup_policy",
	BackupSetup:        "backup_setup",
	BusinessFunction:   "businessfunction",
	CfId:               "cf_id",
	ContactEmail:       "contactemail",
	CostCenter:         "costcenter",
	DeploymentName:     "deploymentname",
	Environment:        "environment",
	IACFramework:       "iacframework",
	Name:               "name",
	OwnerEmail:         "owneremail",
	PatchGroup:         "patchgroup",
	Platform:           "platform",
	Purpose:            "purpose",
	SupportedBy:        "supportedby",
	TerraformId:        "terraform-id",
	TfcWsName:          "tfc_ws_name",
	GitlabRepo:         "gitlab_repo",
	SscanningEnabled:   "sscanning_enabled",
	SecurityException:  "securityexception",
	CreatedByEmail:     "createdbyemail",
	ProjectIONumber:    "projectionumber",
}
