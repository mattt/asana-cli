package cmd

import "testing"

func TestCurrentJSONFields(t *testing.T) {
	jsonFieldsRaw = "name, assignee.name, due_on"
	fields := currentJSONFields()
	if len(fields) != 3 {
		t.Fatalf("currentJSONFields() length = %d, want 3", len(fields))
	}
	if fields[1] != "assignee.name" {
		t.Fatalf("currentJSONFields()[1] = %q, want assignee.name", fields[1])
	}
}
