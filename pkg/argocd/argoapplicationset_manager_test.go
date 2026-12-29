package argocd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"text/template"

	argoApi "github.com/argoproj/argo-cd/v3/pkg/apis/application/v1alpha1"
	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	codebaseApi "github.com/epam/edp-codebase-operator/v2/api/v1"

	cdPipeApi "github.com/epam/edp-cd-pipeline-operator/v2/api/v1"
)

const (
	ns = "default"
)

var testSecretRef = &codebaseApi.GitServerSecretRef{Name: "git-secret"}

func TestArgoApplicationSetManager_CreateApplicationSet(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()

	require.NoError(t, cdPipeApi.AddToScheme(scheme))
	require.NoError(t, argoApi.AddToScheme(scheme))
	require.NoError(t, codebaseApi.AddToScheme(scheme))

	tests := []struct {
		name       string
		pipeline   *cdPipeApi.CDPipeline
		client     func(t *testing.T) client.Client
		wantErr    require.ErrorAssertionFunc
		wantAssert func(t *testing.T, cl client.Client)
	}{
		{
			name: "application set is created successfully",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name:         "pipe1",
					Applications: []string{"app1", "app2"},
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app2",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "gitops",
								Namespace: ns,
								Labels:    gitOpsCodebaseLabels,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitUrlPath: "/company/gitops",
								Type:       codebaseTypeSystem,
								GitServer:  "gitops-git-server",
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "gitops-git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://gerrit.example.com",
								SecretRef: testSecretRef,
							},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						&argoApi.ApplicationSet{},
					),
				)
			},
		},
		{
			name: "failed - multiple gitops codebases exist",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name:         "pipe1",
					Applications: []string{"app1", "app2"},
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app2",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "gitops",
								Namespace: ns,
								Labels:    gitOpsCodebaseLabels,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitUrlPath: "/company/gitops",
								Type:       codebaseTypeSystem,
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "gitops2",
								Namespace: ns,
								Labels:    gitOpsCodebaseLabels,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitUrlPath: "/company/gitops",
								Type:       codebaseTypeSystem,
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "found more than one GitOps codebase")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "failed - wrong gitops codebases type",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name:         "pipe1",
					Applications: []string{"app1", "app2"},
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app2",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "gitops",
								Namespace: ns,
								Labels:    gitOpsCodebaseLabels,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitUrlPath: "/company/gitops",
								Type:       "wrong-type",
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), `gitOps codebase does not have "system" type`)
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "failed - gitops codebase doesn't exist",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name:         "pipe1",
					Applications: []string{"app1", "app2"},
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app2",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "no GitOps codebases found")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "failed - gitops git server doesn't exist",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name:         "pipe1",
					Applications: []string{"app1"},
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer: "git-server",
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "gitops",
								Namespace: ns,
								Labels:    gitOpsCodebaseLabels,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitUrlPath: "/company/gitops",
								Type:       codebaseTypeSystem,
								GitServer:  "gitops-gitserver",
							},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "failed to get gitops GitServer")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "pipeline doesn't contain applications",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name: "pipe1",
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects().
					Build()
			},
			wantErr:    require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "application set already exists",
			pipeline: &cdPipeApi.CDPipeline{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1",
					Namespace: ns,
				},
				Spec: cdPipeApi.CDPipelineSpec{
					Name:         "pipe1",
					Applications: []string{"app1", "app2"},
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
						},
					).
					Build()
			},
			wantErr:    require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cl := tt.client(t)
			m := NewArgoApplicationSetManager(cl)
			err := m.CreateApplicationSet(ctrl.LoggerInto(context.Background(), logr.Discard()), tt.pipeline)

			tt.wantErr(t, err)
			tt.wantAssert(t, cl)
		})
	}
}

func TestArgoApplicationSetManager_CreateApplicationSetGenerators(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()

	require.NoError(t, cdPipeApi.AddToScheme(scheme))
	require.NoError(t, argoApi.AddToScheme(scheme))
	require.NoError(t, codebaseApi.AddToScheme(scheme))

	tests := []struct {
		name       string
		stage      *cdPipeApi.Stage
		client     func(t *testing.T) client.Client
		wantErr    require.ErrorAssertionFunc
		wantAssert func(t *testing.T, cl client.Client)
	}{
		{
			name: "application set generator is created successfully",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{"app1", "app2"},
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer:     "git-server",
								DefaultBranch: "main",
								GitUrlPath:    "/company/app1",
								Versioning: codebaseApi.Versioning{
									Type: codebaseApi.VersioningTypDefault,
								},
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app2",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer:     "git-server",
								DefaultBranch: "main",
								GitUrlPath:    "/company/app1",
								Versioning: codebaseApi.Versioning{
									Type: "semver",
								},
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
						&codebaseApi.CodebaseImageStream{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1-main",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseImageStreamSpec{
								ImageName: "app1-main-image",
							},
						},
						&codebaseApi.CodebaseImageStream{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app2-main",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseImageStreamSpec{
								ImageName: "app2-main-image",
							},
						},
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: argoApi.ApplicationSetSpec{
								Generators: []argoApi.ApplicationSetGenerator{
									{
										List: &argoApi.ListGenerator{
											Elements: []v1.JSON{
												{
													Raw: []byte(`{"stage": "stage1", "codebase": "app-to-be-removed"}`),
												},
												{
													Raw: []byte(`{"stage":"should-skip-stage", "codebase": "go-app"}`),
												},
												{
													Raw: []byte(`{"stage":"stage1", "codebase": "app2"}`),
												},
											},
										},
									},
								},
							},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				appset := &argoApi.ApplicationSet{}
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						appset,
					),
				)

				require.Len(t, appset.Spec.Generators, 1)
				require.Len(t, appset.Spec.Generators[0].List.Elements, 3)

				// Check that elements are sorted by stage, then codebase
				prevStage := ""
				prevCodebase := ""

				for i, rawel := range appset.Spec.Generators[0].List.Elements {
					el := &generatorElement{}
					require.NoError(t, json.Unmarshal(rawel.Raw, el))

					if i > 0 {
						if prevStage == el.Stage {
							require.LessOrEqual(t, prevCodebase, el.Codebase, "elements are not sorted by codebase")
						} else {
							require.Less(t, prevStage, el.Stage, "elements are not sorted by stage")
						}
					}

					prevStage = el.Stage
					prevCodebase = el.Codebase
				}

				expected := map[string]string{
					"app1": `{"cluster":"in-cluster", "codebase":"app1", "gitUrlPath":"company/app1", ` +
						`"imageRepository":"app1-main-image", "imageDigest":"", "imageTag":"NaN", "namespace":"default", ` +
						`"stage":"stage1", "versionType":"default", "customValues":false, ` +
						`"repoURL": "https://github.com/company/app1.git"}`,
					"app2":   `{"stage":"stage1", "codebase": "app2"}`,
					"go-app": `{"stage":"should-skip-stage", "codebase": "go-app"}`,
				}

				for _, rawel := range appset.Spec.Generators[0].List.Elements {
					el := &generatorElement{}
					require.NoError(t, json.Unmarshal(rawel.Raw, el))
					require.Contains(t, expected, el.Codebase)
					require.JSONEq(t, expected[el.Codebase], string(rawel.Raw))
				}
			},
		},
		{
			name: "application set generator is created successfully with empty ApplicationSet",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{"app1"},
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer:     "git-server",
								DefaultBranch: "main",
								GitUrlPath:    "/company/app1",
								Versioning: codebaseApi.Versioning{
									Type: codebaseApi.VersioningTypDefault,
								},
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
						&codebaseApi.CodebaseImageStream{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1-main",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseImageStreamSpec{
								ImageName: "app1-main-image",
							},
						},
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: argoApi.ApplicationSetSpec{},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				appset := &argoApi.ApplicationSet{}
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						appset,
					),
				)

				require.Len(t, appset.Spec.Generators, 1)
				require.Len(t, appset.Spec.Generators[0].List.Elements, 1)
				require.JSONEq(
					t,
					`{"cluster":"in-cluster", "codebase":"app1", "gitUrlPath":"company/app1", `+
						`"imageRepository":"app1-main-image", "imageDigest":"", "imageTag":"NaN", "namespace":"default", `+
						`"stage":"stage1", "versionType":"default", "customValues":false, `+
						`"repoURL": "https://github.com/company/app1.git"}`,
					string(appset.Spec.Generators[0].List.Elements[0].Raw),
				)
			},
		},
		{
			name: "all application set generators already exist",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{"app1"},
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer:     "git-server",
								DefaultBranch: "main",
								GitUrlPath:    "/company/app1",
								Versioning: codebaseApi.Versioning{
									Type: codebaseApi.VersioningTypDefault,
								},
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
						&codebaseApi.CodebaseImageStream{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1-main",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseImageStreamSpec{
								ImageName: "app1-main-image",
							},
						},
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:            "pipe1",
								Namespace:       ns,
								ResourceVersion: "1",
							},
							Spec: argoApi.ApplicationSetSpec{
								Generators: []argoApi.ApplicationSetGenerator{
									{
										List: &argoApi.ListGenerator{
											Elements: []v1.JSON{
												{
													Raw: []byte(
														`{"cluster":"in-cluster", "codebase":"app1", ` +
															`"gitUrlPath":"company/app1", ` +
															`"imageRepository":"app1-main-image", "imageTag":"NaN", ` +
															`"namespace":"default", "stage":"stage1", ` +
															`"versionType":"default", "customValues":false}`,
													),
												},
											},
										},
									},
								},
							},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				appset := &argoApi.ApplicationSet{}
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						appset,
					),
				)

				require.Equal(t, "1", appset.GetResourceVersion())
				require.Len(t, appset.Spec.Generators, 1)
				require.Len(t, appset.Spec.Generators[0].List.Elements, 1)
				require.JSONEq(
					t,
					`{"cluster":"in-cluster", "codebase":"app1", "gitUrlPath":"company/app1", `+
						`"imageRepository":"app1-main-image", "imageTag":"NaN", "namespace":"default", `+
						`"stage":"stage1", "versionType":"default", "customValues":false}`,
					string(appset.Spec.Generators[0].List.Elements[0].Raw),
				)
			},
		},
		{
			name: "empty cd pipeline",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{},
							},
						},
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:            "pipe1",
								Namespace:       ns,
								ResourceVersion: "1",
							},
							Spec: argoApi.ApplicationSetSpec{},
						},
					).
					Build()
			},
			wantErr:    require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "codebase image stream doesn't exist",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{"app1"},
							},
						},
						&codebaseApi.Codebase{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "app1",
								Namespace: ns,
							},
							Spec: codebaseApi.CodebaseSpec{
								GitServer:     "git-server",
								DefaultBranch: "main",
								GitUrlPath:    "/company/app1",
								Versioning: codebaseApi.Versioning{
									Type: codebaseApi.VersioningTypDefault,
								},
							},
						},
						&codebaseApi.GitServer{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "git-server",
								Namespace: ns,
							},
							Spec: codebaseApi.GitServerSpec{
								URL:       "https://github.com",
								SecretRef: testSecretRef,
							},
						},
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:            "pipe1",
								Namespace:       ns,
								ResourceVersion: "1",
							},
							Spec: argoApi.ApplicationSetSpec{},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "failed to get CodebaseImageStream")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "codebase doesn't exist",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{"app1"},
							},
						},
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:            "pipe1",
								Namespace:       ns,
								ResourceVersion: "1",
							},
							Spec: argoApi.ApplicationSetSpec{},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "failed to get Codebase")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "application set doesn't exist",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&cdPipeApi.CDPipeline{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: cdPipeApi.CDPipelineSpec{
								Name:         "pipe1",
								Applications: []string{"app1"},
							},
						},
					).
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "failed to get ArgoApplicationSet")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "pipeline doesn't exist",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
				},
				Spec: cdPipeApi.StageSpec{
					Name:        "stage1",
					CdPipeline:  "pipe1",
					Namespace:   ns,
					ClusterName: cdPipeApi.InCluster,
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects().
					Build()
			},
			wantErr: func(t require.TestingT, err error, i ...interface{}) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "failed to get CDPipeline")
			},
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cl := tt.client(t)
			m := NewArgoApplicationSetManager(cl)
			err := m.CreateApplicationSetGenerators(ctrl.LoggerInto(context.Background(), logr.Discard()), tt.stage)

			tt.wantErr(t, err)
			tt.wantAssert(t, cl)
		})
	}
}

func TestArgoApplicationSetManager_RemoveApplicationSetGenerators(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()

	require.NoError(t, cdPipeApi.AddToScheme(scheme))
	require.NoError(t, argoApi.AddToScheme(scheme))
	require.NoError(t, codebaseApi.AddToScheme(scheme))

	tests := []struct {
		name       string
		stage      *cdPipeApi.Stage
		client     func(t *testing.T) client.Client
		wantErr    require.ErrorAssertionFunc
		wantAssert func(t *testing.T, cl client.Client)
	}{
		{
			name: "application set generator is removed successfully",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
					Labels: map[string]string{
						cdPipeApi.StageCdPipelineLabelName: "pipe1",
					},
				},
				Spec: cdPipeApi.StageSpec{
					Name: "stage1",
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: argoApi.ApplicationSetSpec{
								Generators: []argoApi.ApplicationSetGenerator{
									{
										List: &argoApi.ListGenerator{
											Elements: []v1.JSON{
												{
													Raw: []byte(`{"stage": "stage1", "codebase": "app-to-be-removed"}`),
												},
												{
													Raw: []byte(`{"stage":"should-skip-stage", "codebase": "go-app"}`),
												},
											},
										},
									},
								},
							},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				appset := &argoApi.ApplicationSet{}
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						appset,
					),
				)

				require.Len(t, appset.Spec.Generators, 1)
				require.Len(t, appset.Spec.Generators[0].List.Elements, 1)
				require.JSONEq(
					t,
					string(appset.Spec.Generators[0].List.Elements[0].Raw),
					`{"stage":"should-skip-stage", "codebase": "go-app"}`,
				)
			},
		},
		{
			name: "application set doesn't contain generators",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
					Labels: map[string]string{
						cdPipeApi.StageCdPipelineLabelName: "pipe1",
					},
				},
				Spec: cdPipeApi.StageSpec{
					Name: "stage1",
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
						},
					).
					Build()
			},
			wantErr:    require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "application set doesn't exist",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
					Labels: map[string]string{
						cdPipeApi.StageCdPipelineLabelName: "pipe1",
					},
				},
				Spec: cdPipeApi.StageSpec{
					Name: "stage1",
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects().
					Build()
			},
			wantErr:    require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {},
		},
		{
			name: "element with imageDigest is removed",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
					Labels: map[string]string{
						cdPipeApi.StageCdPipelineLabelName: "pipe1",
					},
				},
				Spec: cdPipeApi.StageSpec{
					Name: "stage1",
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: argoApi.ApplicationSetSpec{
								Generators: []argoApi.ApplicationSetGenerator{
									{
										List: &argoApi.ListGenerator{
											Elements: []v1.JSON{
												{
													Raw: []byte(`{"stage":"stage1","codebase":"app1","imageTag":"0.1.0","imageRepository":"registry/app1","imageDigest":"sha256:abc123","cluster":"in-cluster","namespace":"default","repoURL":"https://github.com/company/app1.git","gitUrlPath":"company/app1","versionType":"default","customValues":false}`),
												},
												{
													Raw: []byte(`{"stage":"stage2","codebase":"app1","imageTag":"0.2.0","imageRepository":"registry/app1","cluster":"in-cluster","namespace":"ns2","repoURL":"https://github.com/company/app1.git","gitUrlPath":"company/app1","versionType":"default","customValues":false}`),
												},
											},
										},
									},
								},
							},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				appset := &argoApi.ApplicationSet{}
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						appset,
					),
				)

				require.Len(t, appset.Spec.Generators[0].List.Elements, 1)

				var remaining generatorElement
				require.NoError(t, json.Unmarshal(appset.Spec.Generators[0].List.Elements[0].Raw, &remaining))
				require.Equal(t, "stage2", remaining.Stage)
			},
		},
		{
			name: "element without imageDigest is removed",
			stage: &cdPipeApi.Stage{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pipe1-stage1",
					Namespace: ns,
					Labels: map[string]string{
						cdPipeApi.StageCdPipelineLabelName: "pipe1",
					},
				},
				Spec: cdPipeApi.StageSpec{
					Name: "stage1",
				},
			},
			client: func(t *testing.T) client.Client {
				return fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(
						&argoApi.ApplicationSet{
							ObjectMeta: metav1.ObjectMeta{
								Name:      "pipe1",
								Namespace: ns,
							},
							Spec: argoApi.ApplicationSetSpec{
								Generators: []argoApi.ApplicationSetGenerator{
									{
										List: &argoApi.ListGenerator{
											Elements: []v1.JSON{
												{
													Raw: []byte(`{"stage":"stage1","codebase":"app1","imageTag":"0.1.0","imageRepository":"registry/app1","cluster":"in-cluster","namespace":"default","repoURL":"https://github.com/company/app1.git","gitUrlPath":"company/app1","versionType":"default","customValues":false}`),
												},
												{
													Raw: []byte(`{"stage":"stage2","codebase":"app2","imageTag":"0.2.0","imageRepository":"registry/app2","imageDigest":"sha256:def456","cluster":"in-cluster","namespace":"ns2","repoURL":"https://github.com/company/app2.git","gitUrlPath":"company/app2","versionType":"default","customValues":false}`),
												},
											},
										},
									},
								},
							},
						},
					).
					Build()
			},
			wantErr: require.NoError,
			wantAssert: func(t *testing.T, cl client.Client) {
				appset := &argoApi.ApplicationSet{}
				require.NoError(t,
					cl.Get(context.Background(),
						client.ObjectKey{
							Namespace: ns,
							Name:      "pipe1",
						},
						appset,
					),
				)

				require.Len(t, appset.Spec.Generators[0].List.Elements, 1)

				var remaining generatorElement
				require.NoError(t, json.Unmarshal(appset.Spec.Generators[0].List.Elements[0].Raw, &remaining))
				require.Equal(t, "stage2", remaining.Stage)
				require.Equal(t, "sha256:def456", remaining.ImageDigest)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cl := tt.client(t)
			m := NewArgoApplicationSetManager(cl)
			err := m.RemoveApplicationSetGenerators(ctrl.LoggerInto(context.Background(), logr.Discard()), tt.stage)

			tt.wantErr(t, err)
			tt.wantAssert(t, cl)
		})
	}
}

func Test_generateTemplatePatch(t *testing.T) {
	appset := generateTemplatePatch("pipe1", "/company/edp-gitops")

	Create := func(name, t string) *template.Template {
		return template.Must(template.New(name).Option("missingkey=error").Parse(t))
	}

	tmpl := Create("appset", appset)

	buf := &bytes.Buffer{}
	err := tmpl.Execute(
		buf,
		map[string]any{
			"customValues":    true,
			"versionType":     "semver",
			"imageTag":        "NaN",
			"imageRepository": "repo1",
			"imageDigest":     "",
			"codebase":        "app1",
			"stage":           "stage1",
			"repoURL":         "https://github.com/company/app1.git",
		},
	)
	require.NoError(t, err)

	y, err := yaml.YAMLToJSON(buf.Bytes())
	require.NotNil(t, y)
	require.NoError(t, err)
}

func Test_generateTemplatePatch_containsImageDigestParam(t *testing.T) {
	patch := generateTemplatePatch("pipe1", "/company/edp-gitops")

	require.Contains(t, patch, "image.digest")
	require.Contains(t, patch, ".imageDigest")
}

func Test_generateTemplatePatch_missingImageDigest_errors(t *testing.T) {
	patch := generateTemplatePatch("pipe1", "/company/edp-gitops")

	tmpl := template.Must(template.New("test").Option("missingkey=error").Parse(patch))

	buf := &bytes.Buffer{}
	err := tmpl.Execute(
		buf,
		map[string]any{
			"customValues":    true,
			"versionType":     "semver",
			"imageTag":        "NaN",
			"imageRepository": "repo1",
			"codebase":        "app1",
			"stage":           "stage1",
			"repoURL":         "https://github.com/company/app1.git",
		},
	)
	require.Error(t, err)
}

func Test_generateTemplatePatch_withDigestValue(t *testing.T) {
	patch := generateTemplatePatch("pipe1", "/company/edp-gitops")

	tmpl := template.Must(template.New("test").Option("missingkey=error").Parse(patch))

	buf := &bytes.Buffer{}
	err := tmpl.Execute(
		buf,
		map[string]any{
			"customValues":    true,
			"versionType":     "default",
			"imageTag":        "0.1.0",
			"imageRepository": "registry.example.com/app1",
			"imageDigest":     "sha256:abc123def456",
			"codebase":        "app1",
			"stage":           "stage1",
			"repoURL":         "https://github.com/company/app1.git",
		},
	)
	require.NoError(t, err)

	rendered := buf.String()
	require.Contains(t, rendered, "sha256:abc123def456")
	require.Contains(t, rendered, "image.digest")

	y, err := yaml.YAMLToJSON([]byte(rendered))
	require.NoError(t, err)
	require.NotNil(t, y)
}

func Test_generateApplicationSet_containsImageDigestHelmParam(t *testing.T) {
	pipeline := &cdPipeApi.CDPipeline{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "pipe1",
			Namespace: ns,
		},
		Spec: cdPipeApi.CDPipelineSpec{
			Name:         "pipe1",
			Applications: []string{"app1"},
		},
	}

	appset := generateApplicationSet(pipeline, "https://gerrit.example.com/gitops.git")

	helmParams := appset.Spec.Template.Spec.Source.Helm.Parameters
	require.Len(t, helmParams, 3)

	paramNames := make([]string, 0, len(helmParams))
	paramValues := make(map[string]string, len(helmParams))

	for _, p := range helmParams {
		paramNames = append(paramNames, p.Name)
		paramValues[p.Name] = p.Value
	}

	require.Contains(t, paramNames, "image.tag")
	require.Contains(t, paramNames, "image.repository")
	require.Contains(t, paramNames, "image.digest")

	require.Equal(t, "{{ .imageTag }}", paramValues["image.tag"])
	require.Equal(t, "{{ .imageRepository }}", paramValues["image.repository"])
	require.Equal(t, "{{ .imageDigest }}", paramValues["image.digest"])

	require.NotNil(t, appset.Spec.TemplatePatch)
	require.Contains(t, *appset.Spec.TemplatePatch, "image.digest")
	require.Contains(t, appset.Spec.GoTemplateOptions, "missingkey=error")
}

func Test_newGeneratorElement_hasEmptyImageDigest(t *testing.T) {
	gen := generatorElement{
		Stage:           "stage1",
		Codebase:        "app1",
		ImageTag:        "NaN",
		ImageRepository: "registry/app1",
		Cluster:         "in-cluster",
		Namespace:       "default",
		RepoURL:         "https://github.com/company/app1.git",
		GitUrlPath:      "company/app1",
		VersionType:     "default",
		CustomValues:    false,
	}

	raw, err := json.Marshal(gen)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"imageDigest":""`)

	var decoded generatorElement
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, "", decoded.ImageDigest)
}

func Test_filterAndUpdateElements_preservesOldElementsWithoutImageDigest(t *testing.T) {
	oldJSON := []byte(`{"stage":"stage1","codebase":"app1","imageTag":"0.1.0","imageRepository":"registry/app1","cluster":"in-cluster","namespace":"default","repoURL":"https://github.com/company/app1.git","gitUrlPath":"company/app1","versionType":"default","customValues":false}`)

	elements := []v1.JSON{
		{Raw: oldJSON},
	}

	newGen := generatorElement{
		Stage:           "stage1",
		Codebase:        "app1",
		ImageTag:        "NaN",
		ImageRepository: "registry/app1",
		ImageDigest:     "",
		Cluster:         "in-cluster",
		Namespace:       "default",
		RepoURL:         "https://github.com/company/app1.git",
		GitUrlPath:      "company/app1",
		VersionType:     "default",
		CustomValues:    false,
	}
	newRaw, err := json.Marshal(newGen)
	require.NoError(t, err)

	stageGenerators := map[string]v1.JSON{
		"app1-stage1": {Raw: newRaw},
	}

	filtered, remaining := filterAndUpdateElements("stage1", elements, stageGenerators)

	require.Len(t, filtered, 1)
	require.Empty(t, remaining)
	require.Equal(t, oldJSON, filtered[0].Raw)
	require.NotContains(t, string(filtered[0].Raw), "imageDigest")
}

func Test_sortElementsByStageAndCodebase_mixedElements(t *testing.T) {
	oldElement := v1.JSON{
		Raw: []byte(`{"stage":"stage1","codebase":"app-old","imageTag":"0.1.0","imageRepository":"registry/app-old","cluster":"in-cluster","namespace":"default","repoURL":"https://github.com/company/app-old.git","gitUrlPath":"company/app-old","versionType":"default","customValues":false}`),
	}
	newElement := v1.JSON{
		Raw: []byte(`{"stage":"stage1","codebase":"app-new","imageTag":"NaN","imageRepository":"registry/app-new","imageDigest":"","cluster":"in-cluster","namespace":"default","repoURL":"https://github.com/company/app-new.git","gitUrlPath":"company/app-new","versionType":"default","customValues":false}`),
	}

	elements := []v1.JSON{newElement, oldElement}

	sorted, err := sortElementsByStageAndCodebase(elements)
	require.NoError(t, err)
	require.Len(t, sorted, 2)

	var el0, el1 generatorElement
	require.NoError(t, json.Unmarshal(sorted[0].Raw, &el0))
	require.NoError(t, json.Unmarshal(sorted[1].Raw, &el1))

	require.Equal(t, "app-new", el0.Codebase)
	require.Equal(t, "app-old", el1.Codebase)

	require.NotContains(t, string(sorted[1].Raw), "imageDigest")
	require.Contains(t, string(sorted[0].Raw), "imageDigest")
}

func Test_processGeneratorListElements_mixedOldAndNewGenerators(t *testing.T) {
	oldElement := v1.JSON{
		Raw: []byte(`{"stage":"stage1","codebase":"app1","imageTag":"0.1.0","imageRepository":"registry/app1","cluster":"in-cluster","namespace":"default","repoURL":"https://github.com/company/app1.git","gitUrlPath":"company/app1","versionType":"default","customValues":false}`),
	}
	otherStageElement := v1.JSON{
		Raw: []byte(`{"stage":"stage2","codebase":"app1","imageTag":"0.2.0","imageRepository":"registry/app1","cluster":"in-cluster","namespace":"ns2","repoURL":"https://github.com/company/app1.git","gitUrlPath":"company/app1","versionType":"default","customValues":false}`),
	}

	generator := &argoApi.ApplicationSetGenerator{
		List: &argoApi.ListGenerator{
			Elements: []v1.JSON{oldElement, otherStageElement},
		},
	}

	newGen := generatorElement{
		Stage:           "stage1",
		Codebase:        "app1",
		ImageTag:        "NaN",
		ImageRepository: "registry/app1",
		ImageDigest:     "",
		Cluster:         "in-cluster",
		Namespace:       "default",
		RepoURL:         "https://github.com/company/app1.git",
		GitUrlPath:      "company/app1",
		VersionType:     "default",
		CustomValues:    false,
	}
	newRaw, err := json.Marshal(newGen)
	require.NoError(t, err)

	stageGenerators := map[string]v1.JSON{
		"app1-stage1": {Raw: newRaw},
	}

	changed, err := processGeneratorListElements("stage1", generator, stageGenerators)
	require.NoError(t, err)
	require.False(t, changed)
	require.Len(t, generator.List.Elements, 2)

	foundStage2 := false

	for _, rawel := range generator.List.Elements {
		var el generatorElement
		require.NoError(t, json.Unmarshal(rawel.Raw, &el))

		if el.Stage == "stage2" {
			foundStage2 = true
		}
	}

	require.True(t, foundStage2, "stage2 element must be preserved")
}

func repoURLTestObjects(app1Server, app2Server, gitOpsServer string) []client.Object {
	objects := make([]client.Object, 0, 6)
	objects = append(objects,
		&cdPipeApi.CDPipeline{
			ObjectMeta: metav1.ObjectMeta{Name: "pipe1", Namespace: ns},
			Spec: cdPipeApi.CDPipelineSpec{
				Name:         "pipe1",
				Applications: []string{"app1", "app2"},
			},
		},
		&codebaseApi.Codebase{
			ObjectMeta: metav1.ObjectMeta{Name: "gitops", Namespace: ns, Labels: gitOpsCodebaseLabels},
			Spec: codebaseApi.CodebaseSpec{
				GitServer:  gitOpsServer,
				GitUrlPath: "/company/gitops",
				Type:       codebaseTypeSystem,
			},
		},
	)

	for app, server := range map[string]string{"app1": app1Server, "app2": app2Server} {
		objects = append(objects,
			&codebaseApi.Codebase{
				ObjectMeta: metav1.ObjectMeta{Name: app, Namespace: ns},
				Spec: codebaseApi.CodebaseSpec{
					GitServer:     server,
					GitUrlPath:    "/company/" + app,
					DefaultBranch: "main",
				},
			},
			&codebaseApi.CodebaseImageStream{
				ObjectMeta: metav1.ObjectMeta{Name: app + "-main", Namespace: ns},
				Spec:       codebaseApi.CodebaseImageStreamSpec{ImageName: app + "-image"},
			},
		)
	}

	return objects
}

func repoURLTestStage(name string) *cdPipeApi.Stage {
	return &cdPipeApi.Stage{
		ObjectMeta: metav1.ObjectMeta{Name: "pipe1-" + name, Namespace: ns},
		Spec: cdPipeApi.StageSpec{
			Name:        name,
			CdPipeline:  "pipe1",
			Namespace:   ns,
			ClusterName: cdPipeApi.InCluster,
		},
	}
}

func newRepoURLTestManager(t *testing.T, objects []client.Object) (
	context.Context,
	client.Client,
	*ArgoApplicationSetManager,
	*cdPipeApi.CDPipeline,
) {
	t.Helper()

	scheme := runtime.NewScheme()

	require.NoError(t, cdPipeApi.AddToScheme(scheme))
	require.NoError(t, argoApi.AddToScheme(scheme))
	require.NoError(t, codebaseApi.AddToScheme(scheme))

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
	ctx := ctrl.LoggerInto(context.Background(), logr.Discard())

	pipeline := &cdPipeApi.CDPipeline{}
	require.NoError(t, cl.Get(ctx, client.ObjectKey{Namespace: ns, Name: "pipe1"}, pipeline))

	return ctx, cl, NewArgoApplicationSetManager(cl), pipeline
}

func getRepoURLs(t *testing.T, cl client.Client) (*argoApi.ApplicationSet, map[string]string) {
	t.Helper()

	appset := &argoApi.ApplicationSet{}
	require.NoError(t, cl.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: "pipe1"}, appset))

	urls := map[string]string{}

	for _, generator := range appset.Spec.Generators {
		for _, rawel := range generator.List.Elements {
			el := &generatorElement{}
			require.NoError(t, json.Unmarshal(rawel.Raw, el))

			urls[el.Codebase+"-"+el.Stage] = el.RepoURL
		}
	}

	return appset, urls
}

func TestArgoApplicationSetManager_RepoURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		gitServers      []codebaseApi.GitServerSpec
		app2ServerIdx   int
		gitOpsServerIdx int
		wantGitOpsURL   string
		wantApp1URL     string
		wantApp2URL     string
	}{
		{
			name: "GitHub",
			gitServers: []codebaseApi.GitServerSpec{
				{URL: "https://github.example.com", GitProvider: codebaseApi.GitProviderGithub, SecretRef: testSecretRef},
			},
			wantGitOpsURL: "https://github.example.com/company/gitops.git",
			wantApp1URL:   "https://github.example.com/company/app1.git",
			wantApp2URL:   "https://github.example.com/company/app2.git",
		},
		{
			name: "GitLab",
			gitServers: []codebaseApi.GitServerSpec{
				{URL: "https://gitlab.example.com", GitProvider: codebaseApi.GitProviderGitlab, SecretRef: testSecretRef},
			},
			wantGitOpsURL: "https://gitlab.example.com/company/gitops.git",
			wantApp1URL:   "https://gitlab.example.com/company/app1.git",
			wantApp2URL:   "https://gitlab.example.com/company/app2.git",
		},
		{
			name: "Bitbucket Cloud",
			gitServers: []codebaseApi.GitServerSpec{
				{URL: "https://bitbucket.org", GitProvider: codebaseApi.GitProviderBitbucket, SecretRef: testSecretRef},
			},
			wantGitOpsURL: "https://bitbucket.org/company/gitops.git",
			wantApp1URL:   "https://bitbucket.org/company/app1.git",
			wantApp2URL:   "https://bitbucket.org/company/app2.git",
		},
		{
			name: "Gerrit",
			gitServers: []codebaseApi.GitServerSpec{
				{
					URL:         "https://gerrit.example.com",
					GitProvider: codebaseApi.GitProviderGerrit,
					SecretRef:   &codebaseApi.GitServerSecretRef{Name: "ci-gerrit"},
				},
			},
			wantGitOpsURL: "https://gerrit.example.com/company/gitops.git",
			wantApp1URL:   "https://gerrit.example.com/company/app1.git",
			wantApp2URL:   "https://gerrit.example.com/company/app2.git",
		},
		{
			name: "port other than 443",
			gitServers: []codebaseApi.GitServerSpec{
				{URL: "https://github.example.com:8443", SecretRef: testSecretRef},
			},
			wantGitOpsURL: "https://github.example.com:8443/company/gitops.git",
			wantApp1URL:   "https://github.example.com:8443/company/app1.git",
			wantApp2URL:   "https://github.example.com:8443/company/app2.git",
		},
		{
			name: "each repository uses its own GitServer",
			gitServers: []codebaseApi.GitServerSpec{
				{URL: "https://gerrit.example.com", GitProvider: codebaseApi.GitProviderGerrit, SecretRef: testSecretRef},
				{URL: "https://github.example.com", GitProvider: codebaseApi.GitProviderGithub, SecretRef: testSecretRef},
			},
			app2ServerIdx:   1,
			gitOpsServerIdx: 1,
			wantGitOpsURL:   "https://github.example.com/company/gitops.git",
			wantApp1URL:     "https://gerrit.example.com/company/app1.git",
			wantApp2URL:     "https://github.example.com/company/app2.git",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			serverName := func(i int) string { return fmt.Sprintf("git-server-%d", i) }
			objects := repoURLTestObjects(serverName(0), serverName(tt.app2ServerIdx), serverName(tt.gitOpsServerIdx))

			for i, spec := range tt.gitServers {
				objects = append(objects, &codebaseApi.GitServer{
					ObjectMeta: metav1.ObjectMeta{Name: serverName(i), Namespace: ns},
					Spec:       spec,
				})
			}

			ctx, cl, m, pipeline := newRepoURLTestManager(t, objects)

			require.NoError(t, m.CreateApplicationSet(ctx, pipeline))
			require.NoError(t, m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1")))

			appset, urls := getRepoURLs(t, cl)

			require.NotNil(t, appset.Spec.TemplatePatch)
			require.Contains(t, *appset.Spec.TemplatePatch, "RepoURL: "+tt.wantGitOpsURL+"\n")
			require.Equal(t, map[string]string{
				"app1-stage1": tt.wantApp1URL,
				"app2-stage1": tt.wantApp2URL,
			}, urls)
		})
	}
}

func repoURLTestGitServer(name string, secretRef *codebaseApi.GitServerSecretRef) *codebaseApi.GitServer {
	return &codebaseApi.GitServer{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
		Spec:       codebaseApi.GitServerSpec{URL: "https://github.example.com", SecretRef: secretRef},
	}
}

func repoURLTestApplicationSet() *argoApi.ApplicationSet {
	return &argoApi.ApplicationSet{
		ObjectMeta: metav1.ObjectMeta{Name: "pipe1", Namespace: ns},
		Spec: argoApi.ApplicationSetSpec{
			Generators: []argoApi.ApplicationSetGenerator{{
				List: &argoApi.ListGenerator{Elements: []v1.JSON{
					{Raw: []byte(`{"stage":"stage1","codebase":"app1"}`)},
					{Raw: []byte(`{"stage":"stage1","codebase":"app2"}`)},
				}},
			}},
		},
	}
}

func TestArgoApplicationSetManager_GitOpsGitServerWithoutSecretRef(t *testing.T) {
	t.Parallel()

	objects := append(
		repoURLTestObjects("git-server", "git-server", "no-secret"),
		repoURLTestGitServer("git-server", testSecretRef),
		repoURLTestGitServer("no-secret", nil),
	)

	ctx, cl, m, pipeline := newRepoURLTestManager(t, objects)

	err := m.CreateApplicationSet(ctx, pipeline)
	require.ErrorContains(t, err, "GitServer no-secret has no secretRef")
	require.ErrorContains(t, err, "see the GitServer status")

	err = m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1"))
	require.ErrorContains(t, err, "failed to get ArgoApplicationSet")
	require.ErrorContains(t, err, "GitServer no-secret has no secretRef")

	err = cl.Get(ctx, client.ObjectKey{Namespace: ns, Name: "pipe1"}, &argoApi.ApplicationSet{})
	require.True(t, k8sErrors.IsNotFound(err), "ApplicationSet must not be created")
}

func TestArgoApplicationSetManager_CodebaseGitServerWithoutSecretRef(t *testing.T) {
	t.Parallel()

	objects := append(
		repoURLTestObjects("git-server", "no-secret", "git-server"),
		repoURLTestGitServer("git-server", testSecretRef),
		repoURLTestGitServer("no-secret", nil),
	)

	ctx, cl, m, pipeline := newRepoURLTestManager(t, objects)

	require.NoError(t, m.CreateApplicationSet(ctx, pipeline))

	before, _ := getRepoURLs(t, cl)

	err := m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1"))
	require.ErrorContains(t, err, "GitServer no-secret has no secretRef")
	require.ErrorContains(t, err, "see the GitServer status")

	after, _ := getRepoURLs(t, cl)
	require.Equal(t, before, after)
}

var refusedURLs = map[string]string{
	"empty value": "",
	"http":        "http://github.example.com",
	"path":        "https://github.example.com/group",
	"credentials": "https://user:fake-password@github.example.com",
	"port 443":    "https://github.example.com:443",
}

func refusedGitServer(url string) *codebaseApi.GitServer {
	gitServer := repoURLTestGitServer("refused", testSecretRef)
	gitServer.Spec.URL = url

	return gitServer
}

func requireURLRefused(t *testing.T, err error, url string) {
	t.Helper()

	require.ErrorContains(t, err, "GitServer refused")
	require.ErrorContains(t, err, "spec.url")
	require.NotContains(t, err.Error(), "fake-password")

	if url != "" {
		require.NotContains(t, err.Error(), url)
	}
}

func TestArgoApplicationSetManager_GitOpsGitServerWithRefusedURL(t *testing.T) {
	t.Parallel()

	for name, url := range refusedURLs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			objects := append(
				repoURLTestObjects("git-server", "git-server", "refused"),
				repoURLTestGitServer("git-server", testSecretRef),
				refusedGitServer(url),
			)

			ctx, cl, m, pipeline := newRepoURLTestManager(t, objects)

			requireURLRefused(t, m.CreateApplicationSet(ctx, pipeline), url)
			requireURLRefused(t, m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1")), url)

			err := cl.Get(ctx, client.ObjectKey{Namespace: ns, Name: "pipe1"}, &argoApi.ApplicationSet{})
			require.True(t, k8sErrors.IsNotFound(err), "ApplicationSet must not be created")
		})
	}
}

func TestArgoApplicationSetManager_CodebaseGitServerWithRefusedURL(t *testing.T) {
	t.Parallel()

	for name, url := range refusedURLs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			objects := append(
				repoURLTestObjects("git-server", "refused", "git-server"),
				repoURLTestGitServer("git-server", testSecretRef),
				refusedGitServer(url),
				repoURLTestApplicationSet(),
			)

			ctx, cl, m, _ := newRepoURLTestManager(t, objects)

			before, _ := getRepoURLs(t, cl)

			requireURLRefused(t, m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1")), url)
			requireURLRefused(t, m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage2")), url)

			after, _ := getRepoURLs(t, cl)
			require.Equal(t, before, after)
		})
	}
}

func TestArgoApplicationSetManager_ErrorNamesFirstApplicationGitServer(t *testing.T) {
	t.Parallel()

	objects := append(
		repoURLTestObjects("no-secret-1", "no-secret-2", "git-server"),
		repoURLTestGitServer("git-server", testSecretRef),
		repoURLTestGitServer("no-secret-1", nil),
		repoURLTestGitServer("no-secret-2", nil),
	)

	ctx, _, m, pipeline := newRepoURLTestManager(t, objects)

	require.NoError(t, m.CreateApplicationSet(ctx, pipeline))

	// Map iteration order is random: one call does not prove the order.
	for range 200 {
		err := m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1"))
		require.ErrorContains(t, err, "GitServer no-secret-1 has no secretRef")
	}
}

func TestArgoApplicationSetManager_StoredElementsWithGitServerWithoutSecretRef(t *testing.T) {
	t.Parallel()

	objects := append(
		repoURLTestObjects("git-server", "no-secret", "git-server"),
		repoURLTestGitServer("git-server", testSecretRef),
		repoURLTestGitServer("no-secret", nil),
		repoURLTestApplicationSet(),
	)

	ctx, cl, m, _ := newRepoURLTestManager(t, objects)

	before, _ := getRepoURLs(t, cl)

	err := m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1"))
	require.ErrorContains(t, err, "GitServer no-secret has no secretRef")

	after, _ := getRepoURLs(t, cl)
	require.Equal(t, before, after)
}

func TestArgoApplicationSetManager_KeepsStoredRepoURL(t *testing.T) {
	t.Parallel()

	storedElement := func(app string) v1.JSON {
		return v1.JSON{Raw: fmt.Appendf(nil,
			`{"stage":"stage1","codebase":%q,"repoURL":"https://stored.example.com/%s"}`, app, app,
		)}
	}
	templatePatch := "RepoURL: https://stored.example.com/gitops\n"

	objects := append(
		repoURLTestObjects("git-server", "git-server", "git-server"),
		repoURLTestGitServer("git-server", testSecretRef),
		&argoApi.ApplicationSet{
			ObjectMeta: metav1.ObjectMeta{Name: "pipe1", Namespace: ns},
			Spec: argoApi.ApplicationSetSpec{
				TemplatePatch: &templatePatch,
				Generators: []argoApi.ApplicationSetGenerator{{
					List: &argoApi.ListGenerator{Elements: []v1.JSON{storedElement("app1"), storedElement("app2")}},
				}},
			},
		},
	)

	ctx, cl, m, pipeline := newRepoURLTestManager(t, objects)

	before, _ := getRepoURLs(t, cl)

	require.NoError(t, m.CreateApplicationSet(ctx, pipeline))
	require.NoError(t, m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage1")))

	after, _ := getRepoURLs(t, cl)
	require.Equal(t, before, after)

	require.NoError(t, m.CreateApplicationSetGenerators(ctx, repoURLTestStage("stage2")))

	appset, urls := getRepoURLs(t, cl)
	require.Equal(t, &templatePatch, appset.Spec.TemplatePatch)
	require.Equal(t, map[string]string{
		"app1-stage1": "https://stored.example.com/app1",
		"app2-stage1": "https://stored.example.com/app2",
		"app1-stage2": "https://github.example.com/company/app1.git",
		"app2-stage2": "https://github.example.com/company/app2.git",
	}, urls)
}
