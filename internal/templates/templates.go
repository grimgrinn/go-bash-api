package templates

var Scripts = map[string]string{
	"template1": `#!/bin/bash
	echo "Template 1"
	date
	hostname
	`,
	"template2": `#!/bin/bash
	echo "Template2"
	whoami
	pwd
	`,
}
