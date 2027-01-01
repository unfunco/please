# Changelog

## [0.3.0](https://github.com/unfunco/please/compare/v0.2.0...v0.3.0) (2027-01-01)


### 🎉 New features

* Add a GitHub Action to set up please ([#47](https://github.com/unfunco/please/issues/47)) ([de225f9](https://github.com/unfunco/please/commit/de225f9a6f0a2aa94dd85ebfa0ec96e85494dd92))
* Support matrix tasks and direct exec ([#49](https://github.com/unfunco/please/issues/49)) ([948c6e7](https://github.com/unfunco/please/commit/948c6e7727fb022cd1cbb87f201d86ae49a59976))


### ⚙️ Continuous integration

* Standardise Dependabot configuration ([#50](https://github.com/unfunco/please/issues/50)) ([476f877](https://github.com/unfunco/please/commit/476f877dffe931d18eb4aa12ade667c017a6854f))


### 🧹 Miscellaneous

* Bump github.com/charmbracelet/x/ansi from 0.12.0 to 0.12.2 ([#51](https://github.com/unfunco/please/issues/51)) ([b6827ce](https://github.com/unfunco/please/commit/b6827ce8d00058cd887260fcd60886bc1c411344))

## [0.2.0](https://github.com/unfunco/please/compare/v0.1.0...v0.2.0) (2027-01-01)


### 🎉 New features

* Preserve direct terminal access with --no-progress ([#37](https://github.com/unfunco/please/issues/37)) ([c571617](https://github.com/unfunco/please/commit/c57161731d746abf1414c13b1af7fa376f191970))
* Select a task file and preview commands without running them ([#34](https://github.com/unfunco/please/issues/34)) ([7addb05](https://github.com/unfunco/please/commit/7addb05b4b9fa94158ea63a184295ae88413a418))


### 🐛 Bug fixes

* Bound memory used by task output with --all ([#30](https://github.com/unfunco/please/issues/30)) ([74f6242](https://github.com/unfunco/please/commit/74f6242d8159e076f72ff1c5e7fe5e03571643b4))
* Cancel running tasks and stop scheduling new ones on interrupt ([#33](https://github.com/unfunco/please/issues/33)) ([dee1f5a](https://github.com/unfunco/please/commit/dee1f5ac0f1f2e5f77152fe1c145fe431a3c72cc))
* Preserve filesystem errors during task discovery ([#39](https://github.com/unfunco/please/issues/39)) ([15ac987](https://github.com/unfunco/please/commit/15ac987bb9d0835b084be3c8f5b0dc6119fdaf36))
* Reject Unicode format controls in task names ([#35](https://github.com/unfunco/please/issues/35)) ([ee6ed25](https://github.com/unfunco/please/commit/ee6ed25de1878ff17d29b7dc5071c4a0863772c1))
* Report output and status write failures with --all ([#32](https://github.com/unfunco/please/issues/32)) ([4b52d84](https://github.com/unfunco/please/commit/4b52d844094695a339586fa12863451a93efead2))
* Show configuration errors when requesting task help ([#36](https://github.com/unfunco/please/issues/36)) ([70bc561](https://github.com/unfunco/please/commit/70bc56105927e0cd63795a7d892b4596cf066a85))
* Track unfinished stderr lines independently of stdout ([#38](https://github.com/unfunco/please/issues/38)) ([df56b45](https://github.com/unfunco/please/commit/df56b45011e3d5c4b8ef2c389521b4cef3ded4d0))
* Validate all tasks before running any steps ([#31](https://github.com/unfunco/please/issues/31)) ([68a20f7](https://github.com/unfunco/please/commit/68a20f775b8737711108a12002dda54c24ecebe9))


### 🔨 Refactoring

* Narrow progress streams and simplify step error handling ([#44](https://github.com/unfunco/please/issues/44)) ([2ee3b86](https://github.com/unfunco/please/commit/2ee3b865155f6b30467f1f7bd0bd02367684c4c8))
* Separate configuration loading from command construction ([#41](https://github.com/unfunco/please/issues/41)) ([da610f6](https://github.com/unfunco/please/commit/da610f6fb5ad8cc73e0dcebe493b5309cddbfa03))


### 🧪 Tests

* Cover task limits, file precedence and spinner timing ([#45](https://github.com/unfunco/please/issues/45)) ([eff623b](https://github.com/unfunco/please/commit/eff623ba291eb2477523ddc7e32adaa4d10fbff8))
* Exercise CLI exit codes, signals and terminal input ([#46](https://github.com/unfunco/please/issues/46)) ([d606002](https://github.com/unfunco/please/commit/d606002bd0020394e4ce957a146d7050af4f6f15))


### ⚙️ Continuous integration

* Include all conventional commit types in the changelog ([#43](https://github.com/unfunco/please/issues/43)) ([2b6a233](https://github.com/unfunco/please/commit/2b6a23342c40f1035315d37b3a9f9d5013b526b7))


### 🧹 Miscellaneous

* Migrate to go.yaml.in/yaml/v3 ([#40](https://github.com/unfunco/please/issues/40)) ([8de8895](https://github.com/unfunco/please/commit/8de88959b7f9b458037967c813be8564a0e75bdc))
* Remove the redundant TestMain ([#42](https://github.com/unfunco/please/issues/42)) ([60d29f3](https://github.com/unfunco/please/commit/60d29f3c5f65c53a751c0bac04b3f19a7f26d34c))
* Upgrade @unfunco/prettier-plugin-yaml to 0.4.3 ([#28](https://github.com/unfunco/please/issues/28)) ([b7492f8](https://github.com/unfunco/please/commit/b7492f8d21fc38eb92649b4deb3aa58ee25b65a2))

## 0.1.0 (2026-12-31)


### 🎉 New features

* Integrate Fang ([#18](https://github.com/unfunco/please/issues/18)) ([e9db66a](https://github.com/unfunco/please/commit/e9db66aabfa4997098fee8cdec899e500d1de690))
* List and run tasks defined in YAML ([#17](https://github.com/unfunco/please/issues/17)) ([f7522bb](https://github.com/unfunco/please/commit/f7522bb44f7510cb03cd3943699425d303e8be95))
* Run every task in a group with --all ([#27](https://github.com/unfunco/please/issues/27)) ([c799592](https://github.com/unfunco/please/commit/c799592765f0a2757951d1ddd70a20de1b47dd65))
* Show progress for named steps ([#22](https://github.com/unfunco/please/issues/22)) ([ba017a6](https://github.com/unfunco/please/commit/ba017a66996f7a52b209d9f04fc6230dc8df1a53))
* Support environment variables in steps ([#26](https://github.com/unfunco/please/issues/26)) ([7863161](https://github.com/unfunco/please/commit/78631613f4808ff363970fe1f46196589a73bc27))


### 🧹 Miscellaneous

* Adopt Meta v0.4.1 workflows ([#12](https://github.com/unfunco/please/issues/12)) ([dde495b](https://github.com/unfunco/please/commit/dde495b0c1c4beee82aad7b46688586d9503f967))
* Apply the MIT license ([#19](https://github.com/unfunco/please/issues/19)) ([df7fc97](https://github.com/unfunco/please/commit/df7fc97ab9f8708e2086b060eb8ad3d31b50a822))
* Bump actions/setup-go from 7.0.0 to 7.1.0 ([#13](https://github.com/unfunco/please/issues/13)) ([97be537](https://github.com/unfunco/please/commit/97be537ce57e09d20d6166be1510ba2ca54e909e))
* Bump github.com/spf13/cobra from 1.4.0 to 1.10.2 ([#11](https://github.com/unfunco/please/issues/11)) ([1445b0b](https://github.com/unfunco/please/commit/1445b0b419c24b4436a15d51e9b4eff377c767d4))
* Bump gopkg.in/yaml.v3 from 3.0.0 to 3.0.1 ([#3](https://github.com/unfunco/please/issues/3)) ([6a9ed48](https://github.com/unfunco/please/commit/6a9ed484772469bebda1c7bb3d1c0ede164a147c))
* Replace demo tasks with formatting tasks ([#24](https://github.com/unfunco/please/issues/24)) ([cc94851](https://github.com/unfunco/please/commit/cc94851bce48a90526762b65a0cfea9fecd1ee3c))
* Upgrade unfunco/meta workflows to v0.4.2 ([#23](https://github.com/unfunco/please/issues/23)) ([9228145](https://github.com/unfunco/please/commit/922814557389d7d084df2c0949b28c198734bb73))
