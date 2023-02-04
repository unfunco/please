// Copyright © 2022 Daniel Morris <daniel@honestempire.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at:
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package please

import (
	"fmt"
	"strings"
	"testing"

	"github.com/MakeNowJust/heredoc/v2"
)

func TestReadConfig_Verb(t *testing.T) {
	yaml := `
tasks:
  do:
    steps:
    - exec: echo "Doing"
`

	config, err := ReadConfig(strings.NewReader(yaml))
	if err != nil {
		t.Error()
	}

	fmt.Println(config)
}

func TestReadConfig_VerbNoun(t *testing.T) {
	sampleYAML := heredoc.Doc(`
		tasks:
		  say:
    		something:
      		  steps:
      		  - exec: echo "Something"
	`)

	config, err := ReadConfig(strings.NewReader(sampleYAML))
	if err != nil {
		t.Error()
	}

	fmt.Println(config)
}
