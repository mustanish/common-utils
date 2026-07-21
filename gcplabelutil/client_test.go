package gcplabelutil

import (
	"testing"
)

// ---------- Tag constant tests ----------

func TestTags_Values(t *testing.T) {
	tests := []struct {
		name     string
		got      Tag
		expected Tag
	}{
		{"AccountType", Tags.AccountType, "accounttype"},
		{"Application", Tags.Application, "application"},
		{"AutopatcherEnabled", Tags.AutopatcherEnabled, "autopatcher_enabled"},
		{"AutopatcherPlan", Tags.AutopatcherPlan, "autopatcher_plan"},
		{"BackupEnabled", Tags.BackupEnabled, "backup_enabled"},
		{"BackupPolicy", Tags.BackupPolicy, "backup_policy"},
		{"BackupSetup", Tags.BackupSetup, "backup_setup"},
		{"BusinessFunction", Tags.BusinessFunction, "businessfunction"},
		{"CfId", Tags.CfId, "cf_id"},
		{"ContactEmail", Tags.ContactEmail, "contactemail"},
		{"CostCenter", Tags.CostCenter, "costcenter"},
		{"DeploymentName", Tags.DeploymentName, "deploymentname"},
		{"Environment", Tags.Environment, "environment"},
		{"IACFramework", Tags.IACFramework, "iacframework"},
		{"Name", Tags.Name, "name"},
		{"OwnerEmail", Tags.OwnerEmail, "owneremail"},
		{"PatchGroup", Tags.PatchGroup, "patchgroup"},
		{"Platform", Tags.Platform, "platform"},
		{"Purpose", Tags.Purpose, "purpose"},
		{"SupportedBy", Tags.SupportedBy, "supportedby"},
		{"TerraformId", Tags.TerraformId, "terraform-id"},
		{"TfcWsName", Tags.TfcWsName, "tfc_ws_name"},
		{"GitlabRepo", Tags.GitlabRepo, "gitlab_repo"},
		{"SscanningEnabled", Tags.SscanningEnabled, "sscanning_enabled"},
		{"SecurityException", Tags.SecurityException, "securityexception"},
		{"CreatedByEmail", Tags.CreatedByEmail, "createdbyemail"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Tags.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}
}

// ---------- Encode tests ----------

func TestEncode_Common(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		tag      Tag
		input    string
		expected string
	}{
		{"simple lowercase", Tags.Application, "myapp", "myapp"},
		{"uppercase to lower", Tags.Application, "MyApp", "myapp"},
		{"spaces to underscore", Tags.Name, "my resource", "my_resource"},
		{"dots to dash", Tags.Platform, "v1.2.3", "v1-2-3"},
		{"commas to dash", Tags.Purpose, "a,b,c", "a-b-c"},
		{"semicolons to dash", Tags.Purpose, "a;b;c", "a-b-c"},
		{"single quotes removed", Tags.Name, "it's", "its"},
		{"plus removed", Tags.Name, "a+b", "ab"},
		{"ampersand removed", Tags.Name, "a&b", "ab"},
		{"at to underscore", Tags.Name, "user@host", "user_host"},
		{"mixed special chars", Tags.Name, "Hello World; v1.0 & more", "hello_world-_v1-0__more"},
		{"empty string", Tags.Application, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Encode(tt.tag, tt.input)
			if result != tt.expected {
				t.Errorf("Encode(%q, %q) = %q, want %q", tt.tag, tt.input, result, tt.expected)
			}
		})
	}
}

func TestEncode_GitlabRepo(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"single slash", "group/repo", "group.repo"},
		{"nested groups", "org/team/repo", "org.team.repo"},
		{"uppercase to lower", "Group/Repo", "group.repo"},
		{"no slash", "repo", "repo"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Encode(Tags.GitlabRepo, tt.input)
			if result != tt.expected {
				t.Errorf("Encode(GitlabRepo, %q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestEncode_Email(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		tag      Tag
		input    string
		expected string
	}{
		{"simple email - ContactEmail", Tags.ContactEmail, "john.doe@example.com", "john-doe_example-com"},
		{"simple email - OwnerEmail", Tags.OwnerEmail, "john.doe@example.com", "john-doe_example-com"},
		{"simple email - CreatedByEmail", Tags.CreatedByEmail, "john.doe@example.com", "john-doe_example-com"},
		{"email with plus", Tags.ContactEmail, "john+tag@example.com", "johntag_example-com"},
		{"email uppercase", Tags.ContactEmail, "John.Doe@example.COM", "john-doe_example-com"},
		{"email with dots in local", Tags.OwnerEmail, "first.middle.last@corp.example.com", "first-middle-last_corp-example-com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Encode(tt.tag, tt.input)
			if result != tt.expected {
				t.Errorf("Encode(%q, %q) = %q, want %q", tt.tag, tt.input, result, tt.expected)
			}
		})
	}
}

// ---------- Decode tests ----------

func TestDecode_Common(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		tag      Tag
		input    string
		expected string
	}{
		{"underscore to space", Tags.Application, "my_app", "my app"},
		{"dash to dot", Tags.Platform, "v1-2-3", "v1.2.3"},
		{"no special chars", Tags.Name, "simple", "simple"},
		{"mixed", Tags.Name, "hello_world-v1", "hello world.v1"},
		{"empty string", Tags.Application, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Decode(tt.tag, tt.input)
			if result != tt.expected {
				t.Errorf("Decode(%q, %q) = %q, want %q", tt.tag, tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecode_Email(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		tag      Tag
		input    string
		expected string
	}{
		{"simple encoded email", Tags.ContactEmail, "john-doe_example-com", "john.doe@example.com"},
		{"OwnerEmail decode", Tags.OwnerEmail, "john-doe_example-com", "john.doe@example.com"},
		{"CreatedByEmail decode", Tags.CreatedByEmail, "john-doe_example-com", "john.doe@example.com"},
		{"no underscore fallback", Tags.ContactEmail, "nounderscore", "nounderscore"},
		{"multi-part domain", Tags.ContactEmail, "user_corp-example-com", "user@corp.example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Decode(tt.tag, tt.input)
			if result != tt.expected {
				t.Errorf("Decode(%q, %q) = %q, want %q", tt.tag, tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecode_ProjectIONumber(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple io number", "io-12345", "IO.12345"},
		{"project number with underscore", "proj_001", "PROJ 001"},
		{"already uppercase chars", "abc-def", "ABC.DEF"},
		{"mixed underscores and dashes", "io_num-123", "IO NUM.123"},
		{"no special chars", "project123", "PROJECT123"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Decode(Tags.ProjectIONumber, tt.input)
			if result != tt.expected {
				t.Errorf("Decode(ProjectIONumber, %q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecode_GitlabRepo(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"single dot", "group.repo", "group/repo"},
		{"multiple dots", "org.team.repo", "org/team/repo"},
		{"uppercase to lower", "Group.Repo", "group/repo"},
		{"no dot", "repo", "repo"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Decode(Tags.GitlabRepo, tt.input)
			if result != tt.expected {
				t.Errorf("Decode(GitlabRepo, %q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecode_Identity(t *testing.T) {
	client := &GcpLabelClient{}

	tests := []struct {
		name  string
		tag   Tag
		input string
	}{
		{"ApplicationUuid unchanged", Tags.ApplicationUuid, "a1b2c3d4-e5f6-7890-abcd-ef1234567890"},
		{"TfcWsName unchanged", Tags.TfcWsName, "my_workspace-name"},
		{"ApplicationUuid empty", Tags.ApplicationUuid, ""},
		{"TfcWsName empty", Tags.TfcWsName, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Decode(tt.tag, tt.input)
			if result != tt.input {
				t.Errorf("Decode(%q, %q) = %q, want %q", tt.tag, tt.input, result, tt.input)
			}
		})
	}
}

// ---------- Round-trip tests ----------

func TestEncodeDecode_RoundTrip(t *testing.T) {
	client := &GcpLabelClient{}

	// Note: round-trip is lossy for deleted chars and casing,
	// so we only test inputs that survive the round-trip intact.
	tests := []struct {
		name  string
		tag   Tag
		input string
	}{
		{"simple email", Tags.ContactEmail, "john.doe@example.com"},
		{"plain lowercase", Tags.Application, "myapp"},
		{"gitlab repo", Tags.GitlabRepo, "group/repo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := client.Encode(tt.tag, tt.input)
			decoded := client.Decode(tt.tag, encoded)
			if decoded != tt.input {
				t.Errorf("Round-trip failed for %q: Encode→%q, Decode→%q", tt.input, encoded, decoded)
			}
		})
	}
}

