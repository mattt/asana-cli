package secrets

import "os"

func getenvToken() string {
	return os.Getenv("ASANA_PAT")
}
