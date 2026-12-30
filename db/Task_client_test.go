package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTemplate_ValidateClientTask(t *testing.T) {
	tests := []struct {
		name string
		task Task
		// expected error, by value of Template.AllowOverrideArgsInTask
		lockedErr bool
		openErr   bool
	}{
		{"plain run", Task{}, false, false},
		{"empty environment", Task{Environment: `{}`, Secret: `{}`}, false, false},
		{"playbook of the template", Task{Playbook: "app.yml"}, false, false},
		{"another playbook", Task{Playbook: "site.yml"}, true, false},
		{"same playbook spelled otherwise", Task{Playbook: "./app.yml"}, true, false},
		{"declared var", Task{Environment: `{"build":"1.0-1"}`}, false, false},
		{"declared var out of its list", Task{Environment: `{"build":"{{ 1 }}"}`}, true, true},
		{"undeclared var", Task{Environment: `{"ansible_ssh_common_args":"-o ProxyCommand=id"}`}, true, false},
		{"undeclared list", Task{Environment: `{"daemons":["nginx"]}`}, true, false},
		{"undeclared var in secret", Task{Secret: `{"ansible_host":"x"}`}, true, false},
		{"environment is not an object", Task{Environment: `[1]`}, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, open := range []bool{false, true} {
				tpl := Template{
					Playbook:                "app.yml",
					AllowOverrideArgsInTask: open,
					SurveyVars: []SurveyVar{{
						Name:   "build",
						Type:   SurveyVarEnum,
						Values: []SurveyVarEnumValue{{Name: "1.0-1", Value: "1.0-1"}},
					}},
				}

				wantErr := tt.lockedErr
				if open {
					wantErr = tt.openErr
				}

				err := tpl.ValidateClientTask(tt.task)
				if wantErr {
					assert.Error(t, err, "allow_override_args_in_task=%v", open)
				} else {
					assert.NoError(t, err, "allow_override_args_in_task=%v", open)
				}
			}
		})
	}
}
