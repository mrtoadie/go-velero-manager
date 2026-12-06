// internal/velero/namespace.go
package velero

import (
	"strings"
)

func FetchNamespaces() ([]string, error) {
	output, err := executeCommand("kubectl", "get", "namespace", "-o", "jsonpath={.items[*].metadata.name}")
	if err != nil {
		return nil, err
	}

	names := strings.Fields(output)
	return names, nil
}

func ExecuteCommandRaw(name string, args ...string) (string, error) {
	return executeCommand(name, args...)
}
