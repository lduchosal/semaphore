package db

import "github.com/semaphoreui/semaphore/pkg/common_errors"

// ValidateClientTask checks what a client asks for in a new task against what
// the template lets a task change. Without it, a user who may only run tasks
// could turn a template into any other playbook of its repository, or set any
// variable of the run.
//
// Both are allowed when the template lets a task pass its own CLI arguments:
// such a task can already set any variable (--extra-vars), and whoever may run
// it is trusted with the whole command line.
//
// It covers tasks created through the API. Schedules, integrations and
// workflows are configured by users who manage the project's resources.
func (tpl *Template) ValidateClientTask(task Task) error {
	if task.Playbook != "" && task.Playbook != tpl.Playbook && !tpl.AllowOverrideArgsInTask {
		return common_errors.NewValidationError(
			"the template does not allow a task to run another playbook")
	}

	return ValidateTaskSurveyValues(
		tpl.SurveyVars, task.Environment, task.Secret, tpl.AllowOverrideArgsInTask)
}
