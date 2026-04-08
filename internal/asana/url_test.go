package asana

import "testing"

func TestParseResourceFromURL(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantType  ResourceType
		wantGID   string
		expectErr bool
	}{
		{
			name:     "task new style",
			input:    "https://app.asana.com/1/1136072735667094/project/1200673194522790/task/1213905066926090",
			wantType: ResourceTask,
			wantGID:  "1213905066926090",
		},
		{
			name:     "project new style",
			input:    "https://app.asana.com/1/1136072735667094/project/1200673194522790",
			wantType: ResourceProject,
			wantGID:  "1200673194522790",
		},
		{
			name:     "legacy task",
			input:    "https://app.asana.com/0/1200673194522790/1213905066926090",
			wantType: ResourceTask,
			wantGID:  "1213905066926090",
		},
		{
			name:      "invalid host",
			input:     "https://example.com/foo",
			expectErr: true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			resourceType, gid, err := ParseResourceFromURL(testCase.input)
			if testCase.expectErr {
				if err == nil {
					t.Fatalf("ParseResourceFromURL(%q) expected error", testCase.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseResourceFromURL(%q) unexpected error: %v", testCase.input, err)
			}
			if resourceType != testCase.wantType {
				t.Fatalf("resource type = %q, want %q", resourceType, testCase.wantType)
			}
			if gid != testCase.wantGID {
				t.Fatalf("gid = %q, want %q", gid, testCase.wantGID)
			}
		})
	}
}
