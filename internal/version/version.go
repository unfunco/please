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

// Package version contains version information for the please command.
package version

// Version is the semantic version of the please command.
// This does not need to be changed manually, it is set using linker flags by
// the system responsible for building and releasing the please binary.
var Version = "v0.0.0"
