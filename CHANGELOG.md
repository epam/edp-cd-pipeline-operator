<a name="unreleased"></a>
## [Unreleased]


<a name="v2.35.0"></a>
## v2.35.0 - 2026-12-14
### Features

- replace self-signed cert generation with cert-manager
- add image digest support to ApplicationSet template
- Use label selector for CodebaseImageStream ([#135](https://github.com/epam/edp-cd-pipeline-operator/issues/135))
- Implement cluster secret connectivity status check ([#118](https://github.com/epam/edp-cd-pipeline-operator/issues/118))
- Enhance cluster secret processing with new label handling ([#111](https://github.com/epam/edp-cd-pipeline-operator/issues/111))
- Add validation webhook for protected resources ([#113](https://github.com/epam/edp-cd-pipeline-operator/issues/113))
- Improve namespace deletion handling ([#114](https://github.com/epam/edp-cd-pipeline-operator/issues/114))
- Implement AWS IRSA authentication for cluster access ([#111](https://github.com/epam/edp-cd-pipeline-operator/issues/111))
- Enable flexible naming for default OIDC groups ([#106](https://github.com/epam/edp-cd-pipeline-operator/issues/106))
- Add Description property to CDPipeline ([#104](https://github.com/epam/edp-cd-pipeline-operator/issues/104))
- Add Stage CR namespace validation for multitenancy ([#96](https://github.com/epam/edp-cd-pipeline-operator/issues/96))
- Add namespace validation in Stage CR ([#91](https://github.com/epam/edp-cd-pipeline-operator/issues/91))
- Add ConfigMap creation for Stage ([#78](https://github.com/epam/edp-cd-pipeline-operator/issues/78))
- Add new deploy trigger type Auto-stable ([#75](https://github.com/epam/edp-cd-pipeline-operator/issues/75))
- Add cleanTemplate field to the Stage CR ([#66](https://github.com/epam/edp-cd-pipeline-operator/issues/66))
- Remove deprecated v1alpha1 versions from the operator ([#64](https://github.com/epam/edp-cd-pipeline-operator/issues/64))
- Remove CodebaseImageStream if Stage is removed ([#60](https://github.com/epam/edp-cd-pipeline-operator/issues/60))
- Remove deprecated loft-sh kiosk ([#55](https://github.com/epam/edp-cd-pipeline-operator/issues/55))
- Narrow the scope of permissions for operator ([#52](https://github.com/epam/edp-cd-pipeline-operator/issues/52))
- Add support for multiple GitServers ([#37](https://github.com/epam/edp-cd-pipeline-operator/issues/37))
- Create ArgoCD cluster secret ([#30](https://github.com/epam/edp-cd-pipeline-operator/issues/30))
- Use kubeconfig format for external clusters ([#28](https://github.com/epam/edp-cd-pipeline-operator/issues/28))
- Add ArgoCD ApplicationSet customValues flag ([#25](https://github.com/epam/edp-cd-pipeline-operator/issues/25))
- Add triggerTemplate field to the Stage ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Use Argo CD ApplicationSet to manage deployments across CDPipeline ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Enable Capsule Tenant modification from values.yaml ([#13](https://github.com/epam/edp-cd-pipeline-operator/issues/13))
- Add multi-cluster support for the operator ([#10](https://github.com/epam/edp-cd-pipeline-operator/issues/10))
- Create capsule tenant resource ([#4](https://github.com/epam/edp-cd-pipeline-operator/issues/4))
- Add capsule support for multi-tenancy ([#9](https://github.com/epam/edp-cd-pipeline-operator/issues/9))

### Bug Fixes

- Refuse a bad CDPipeline or Stage name on create
- Refuse a Stage name that its CDPipeline already uses
- Retry signature and Rekor lookups in the release workflow
- Bump github.com/klauspost/compress to v1.20.4
- Bump golang.org/x/net to v0.62.0
- Use ssh.bitbucket.org in Argo CD ApplicationSets for Bitbucket Cloud
- reject a duplicate Stage order in a CDPipeline
- verify ownership of the Stage target namespace
- migrate chainsaw capsule-integration suite to Capsule 0.14.3
- restrict the ESO secret-manager Role to the regcred secret
- support both v1 and v1beta1 External Secrets APIs and clean up eso RoleBindings
- reduce cd-pipeline-operator permissions to its call sites
- Resolve $namespace binding in chainsaw e2e tests
- Purge stale environment label from CodebaseImageStream
- bump codebase-operator to preserve image digest in CBIS
- Improve error handling in ClusterSecret reconciliation ([#160](https://github.com/epam/edp-cd-pipeline-operator/issues/160))
- Use the lightweight /api endpoint to check cluster connection ([#140](https://github.com/epam/edp-cd-pipeline-operator/issues/140))
- Resolve repo path issue in ApplicationSet with GitServers ([#86](https://github.com/epam/edp-cd-pipeline-operator/issues/86))
- Fix string concatenation for generating gitopsRepoUrl ([#25](https://github.com/epam/edp-cd-pipeline-operator/issues/25))
- We have to use git over ssh for customValues in ApplicationSet ([#25](https://github.com/epam/edp-cd-pipeline-operator/issues/25))
- ArgoCD ApplicationSet customValues invalid patch ([#25](https://github.com/epam/edp-cd-pipeline-operator/issues/25))
- Generate ApplicationSet with pipeline name and namespace ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Generate ApplicationSet with pipeline name and namespace ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Deleting Stage with invalid cluster configuration ([#10](https://github.com/epam/edp-cd-pipeline-operator/issues/10))
- Add access to namespace secrets to get external cluster access ([#10](https://github.com/epam/edp-cd-pipeline-operator/issues/10))
- Stage creation failed with custom namespace ([#15](https://github.com/epam/edp-cd-pipeline-operator/issues/15))
- Namespace is not cleaned for the external cluster ([#10](https://github.com/epam/edp-cd-pipeline-operator/issues/10))
- Use edp-config configmap for docker registry url ([#11](https://github.com/epam/edp-cd-pipeline-operator/issues/11))
- Skip multi-tenancy engines for external cluster ([#10](https://github.com/epam/edp-cd-pipeline-operator/issues/10))

### Code Refactoring

- Update codebasebranch label to improve consistency ([#135](https://github.com/epam/edp-cd-pipeline-operator/issues/135))
- Align default TriggerTemplate name ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Remove deprecated edpName parameter ([#5](https://github.com/epam/edp-cd-pipeline-operator/issues/5))
- Move tenancyEngine flag out of global section ([#9](https://github.com/epam/edp-cd-pipeline-operator/issues/9))

### Testing

- fix argocd secret race in clustersecret suite
- Migrate e2e test from kuttl to chainsaw ([#153](https://github.com/epam/edp-cd-pipeline-operator/issues/153))
- Update capsule to 0.7.2 in e2e tests ([#88](https://github.com/epam/edp-cd-pipeline-operator/issues/88))
- Ensure Argo CD ApplicationSet has expected values ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Update caspule version to the latest stable ([#28](https://github.com/epam/edp-cd-pipeline-operator/issues/28))
- Update caspule version to the latest stable ([#14](https://github.com/epam/edp-cd-pipeline-operator/issues/14))
- Add e2e for the custom namespace feature ([#15](https://github.com/epam/edp-cd-pipeline-operator/issues/15))
- Run e2e tests on Github PR/Merge ([#14](https://github.com/epam/edp-cd-pipeline-operator/issues/14))
- Add e2e tests. Start with capsule tenancy feature ([#14](https://github.com/epam/edp-cd-pipeline-operator/issues/14))

### Routine

- Cache CI tools by version
- Update current development version
- Bump Go to 1.27.3
- Update current development version
- Bump Go to 1.26.9
- Update current development version
- Update current development version
- Update current development version
- Bump github.com/argoproj/argo-cd/v3 from 3.2.11 to 3.3.9
- Update current development version
- update commit message patterns and CHANGELOG
- Update current development version
- Update current development version
- Update Operator SDK from v1.39.2 to v1.42.0 ([#180](https://github.com/epam/edp-cd-pipeline-operator/issues/180))
- Update CI configuration and KubeRocketAI ([#170](https://github.com/epam/edp-cd-pipeline-operator/issues/170))
- Update KubeRocketAI ([#170](https://github.com/epam/edp-cd-pipeline-operator/issues/170))
- Setup KubeRocketAI ([#170](https://github.com/epam/edp-cd-pipeline-operator/issues/170))
- Update current development version ([#168](https://github.com/epam/edp-cd-pipeline-operator/issues/168))
- Bump Codecov version ([#164](https://github.com/epam/edp-cd-pipeline-operator/issues/164))
- Bump CodeQL version ([#164](https://github.com/epam/edp-cd-pipeline-operator/issues/164))
- Allow overriding securityContext ([#162](https://github.com/epam/edp-cd-pipeline-operator/issues/162))
- Update current development version ([#156](https://github.com/epam/edp-cd-pipeline-operator/issues/156))
- Make ApplicationSet generators sorted ([#151](https://github.com/epam/edp-cd-pipeline-operator/issues/151))
- Add Multi-architecture build support ([#149](https://github.com/epam/edp-cd-pipeline-operator/issues/149))
- Update current development version ([#133](https://github.com/epam/edp-cd-pipeline-operator/issues/133))
- Rename ConfigMap from 'edp-config' to 'krci-config' ([#124](https://github.com/epam/edp-cd-pipeline-operator/issues/124))
- Add ImagePullSecrets field support ([#131](https://github.com/epam/edp-cd-pipeline-operator/issues/131))
- Update current development version ([#128](https://github.com/epam/edp-cd-pipeline-operator/issues/128))
- Align ApplicationSet to use semver versioning ([#122](https://github.com/epam/edp-cd-pipeline-operator/issues/122))
- Add support for ServiceAccount annotations ([#120](https://github.com/epam/edp-cd-pipeline-operator/issues/120))
- Update current development version ([#108](https://github.com/epam/edp-cd-pipeline-operator/issues/108))
- Update current development version ([#102](https://github.com/epam/edp-cd-pipeline-operator/issues/102))
- Update Capsule CRD version ([#98](https://github.com/epam/edp-cd-pipeline-operator/issues/98))
- Update current development version ([#94](https://github.com/epam/edp-cd-pipeline-operator/issues/94))
- Update Pull Request Template ([#82](https://github.com/epam/edp-cd-pipeline-operator/issues/82))
- Update current development version ([#80](https://github.com/epam/edp-cd-pipeline-operator/issues/80))
- Update Kubernetes version ([#66](https://github.com/epam/edp-cd-pipeline-operator/issues/66))
- Update KubeRocketCI names and documentation links ([#69](https://github.com/epam/edp-cd-pipeline-operator/issues/69))
- Update current development version ([#58](https://github.com/epam/edp-cd-pipeline-operator/issues/58))
- Update helm-docs to the latest stable ([#44](https://github.com/epam/edp-cd-pipeline-operator/issues/44))
- Remove unused RBAC for secretManager own parameter ([#52](https://github.com/epam/edp-cd-pipeline-operator/issues/52))
- Bump to Go 1.22 ([#49](https://github.com/epam/edp-cd-pipeline-operator/issues/49))
- Use Go cache for helm-docs installation ([#44](https://github.com/epam/edp-cd-pipeline-operator/issues/44))
- Update kuttle to version 0.16 ([#44](https://github.com/epam/edp-cd-pipeline-operator/issues/44))
- Add codeowners file to the repo ([#40](https://github.com/epam/edp-cd-pipeline-operator/issues/40))
- Migrate from gerrit to github pipelines ([#35](https://github.com/epam/edp-cd-pipeline-operator/issues/35))
- Bump google.golang.org/protobuf from 1.31.0 to 1.33.0 ([#30](https://github.com/epam/edp-cd-pipeline-operator/issues/30))
- Update current development version ([#29](https://github.com/epam/edp-cd-pipeline-operator/issues/29))
- Add link to guide for managing namespace ([#162](https://github.com/epam/edp-cd-pipeline-operator/issues/162))
- Bump argo cd dependency ([#25](https://github.com/epam/edp-cd-pipeline-operator/issues/25))
- Bump github.com/argoproj/argo-cd/v2 ([#24](https://github.com/epam/edp-cd-pipeline-operator/issues/24))
- Bump github.com/cloudflare/circl from 1.3.3 to 1.3.7 ([#21](https://github.com/epam/edp-cd-pipeline-operator/issues/21))
- Bump github.com/go-git/go-git/v5 from 5.8.1 to 5.11.0 ([#21](https://github.com/epam/edp-cd-pipeline-operator/issues/21))
- Remove deprecated jobProvisioning field from Stage ([#20](https://github.com/epam/edp-cd-pipeline-operator/issues/20))
- Update current development version ([#19](https://github.com/epam/edp-cd-pipeline-operator/issues/19))
- Update release flow GH Action ([#17](https://github.com/epam/edp-cd-pipeline-operator/issues/17))
- Update GH Actions version of the steps ([#17](https://github.com/epam/edp-cd-pipeline-operator/issues/17))
- Update current development version ([#16](https://github.com/epam/edp-cd-pipeline-operator/issues/16))
- Bump golang.org/x/net from 0.8.0 to 0.17.0 ([#12](https://github.com/epam/edp-cd-pipeline-operator/issues/12))
- Remove jenkins admin-console perf operator logic ([#8](https://github.com/epam/edp-cd-pipeline-operator/issues/8))
- Upgrade Go to 1.20 ([#7](https://github.com/epam/edp-cd-pipeline-operator/issues/7))
- Update current development version ([#6](https://github.com/epam/edp-cd-pipeline-operator/issues/6))
- Update current development version ([#3](https://github.com/epam/edp-cd-pipeline-operator/issues/3))

### Documentation

- Update chart version in the README install example
- add CLAUDE.md with repository guidance
- Update changelog file for release notes ([#73](https://github.com/epam/edp-cd-pipeline-operator/issues/73))
- Update CHANGELOG md ([#73](https://github.com/epam/edp-cd-pipeline-operator/issues/73))
- Add description for secretManager parameter ([#27](https://github.com/epam/edp-cd-pipeline-operator/issues/27))
- Add a link to the ESO configuration in the values.yaml file ([#26](https://github.com/epam/edp-cd-pipeline-operator/issues/26))
- Update README md file ([#132](https://github.com/epam/edp-cd-pipeline-operator/issues/132))

### BREAKING CHANGE:


with manageNamespace=false, pre-created target
namespaces must carry app.edp.epam.com/tenant=<operator namespace>.
Stages on unlabeled namespaces stop reconciling after upgrade (status
failed); nothing is deleted and earlier tenant-admin RoleBindings are
not cleaned up.

Helm parameter kioskEnabled was removed. Use instead --set global.tenancyEngine=kiosk.


[Unreleased]: https://github.com/epam/edp-cd-pipeline-operator/compare/v2.35.0...HEAD
