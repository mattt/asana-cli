package asana

import (
	"fmt"
	"net/url"
	"strings"
)

type ResourceType string

const (
	ResourceTask      ResourceType = "task"
	ResourceProject   ResourceType = "project"
	ResourceWorkspace ResourceType = "workspace"
)

func ParseResourceFromURL(input string) (ResourceType, string, error) {
	parsed, err := url.Parse(strings.TrimSpace(input))
	if err != nil {
		return "", "", fmt.Errorf("parse url: %w", err)
	}
	if !strings.EqualFold(parsed.Host, "app.asana.com") {
		return "", "", fmt.Errorf("not an Asana URL")
	}

	parts := splitPath(parsed.Path)
	if len(parts) < 2 {
		return "", "", fmt.Errorf("unsupported Asana URL path")
	}

	// New style:
	// /1/<workspace-gid>/project/<project-gid>/task/<task-gid>
	// /1/<workspace-gid>/project/<project-gid>
	// /1/<workspace-gid>
	if parts[0] == "1" {
		if len(parts) >= 6 && parts[2] == "project" && parts[4] == "task" {
			return ResourceTask, parts[5], nil
		}
		if len(parts) >= 4 && parts[2] == "project" {
			return ResourceProject, parts[3], nil
		}
		if len(parts) >= 2 {
			return ResourceWorkspace, parts[1], nil
		}
	}

	// Legacy style:
	// /0/<project-gid>/<task-gid>
	// /0/<project-gid>
	if parts[0] == "0" {
		if len(parts) >= 3 {
			return ResourceTask, parts[2], nil
		}
		if len(parts) >= 2 {
			return ResourceProject, parts[1], nil
		}
	}

	return "", "", fmt.Errorf("unsupported Asana URL path")
}

func splitPath(path string) []string {
	raw := strings.Split(strings.Trim(path, "/"), "/")
	parts := make([]string, 0, len(raw))
	for _, part := range raw {
		part = strings.TrimSpace(part)
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}
