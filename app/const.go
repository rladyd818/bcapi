package app

var requiredSystemArgs = map[string]string{
	flagSystemRunMode: SystemRunMode,
	flagSystemMode:    SystemMode,
	flagLogSystemMode: LogSystemMode,
}

const (
	// 프로그램 실행 인자
	// ex) go run main.go --srm=MAFIAAPPAPI -sm=LOC -lsm=LOC -ar=true
	flagSystemRunMode   = "srm" // required
	flagSystemMode      = "sm"  // required
	flagLogSystemMode   = "lsm" // required
	flagAwsAssumeRoleYn = "ar"  // not required

	SystemRunMode   = "SYSTEM_RUN_MODE"    // required
	SystemMode      = "SYSTEM_MODE"        // required
	LogSystemMode   = "LOG_SYSTEM_MODE"    // required
	AwsAssumeRoleYn = "AWS_ASSUME_ROLE_YN" // not required
)

const (
	systemRunModeMafiaAppAPI = "MAFIAAPPAPI"
	systemRunModeMafiaMngAPI = "MAFIAMNGAPI"
	systemRunModeMafiaBatch  = "MAFIABATCH"

	systemModeReal  = "REL"
	systemModeStage = "STG"
	systemModeDev   = "DEV"
	systemModeLocal = "LOC"
)

const (
	roleNameSystemRunModeBatch = "batch"
	roleNameSystemRunModeApp   = "bnd"
	roleNameSystemRunModeMng   = "bof"

	roleNameSystemModeRel = "prd"
	roleNameSystemModeDev = "dev"
	roleNameSystemModeStg = "stg"
)
