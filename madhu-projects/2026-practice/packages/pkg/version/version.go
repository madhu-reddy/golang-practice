package version

var Version = "0.1.0"

func GetVersionString(name string) string {
	return name + " v" + Version
}
