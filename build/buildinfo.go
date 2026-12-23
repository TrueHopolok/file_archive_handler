package build

var (
	ShortLogsFlag string = "true"
	ShortLogs     bool   = ShortLogsFlag == "true"

	/*
		GlobalVersion updated each release
			major - >=1 components got major update
			minor - >=1 components got minor update, but none got major update
			patch - >=1 components got patch update, but none got minor nor major updates
	*/
	GlobalVersion string = "v1.5.1"

	CliVersion  string = "v1.4.1"
	CoreVersion string = "v1.4.0"
	GuiVersion  string = "v0.0.0"
)
