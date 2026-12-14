package webhook

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	pipelineApi "github.com/epam/edp-cd-pipeline-operator/v2/api/v1"
)

const (
	cdPipelineNameMessage     = "metadata.name must be a DNS label of at most 60 characters"
	cdPipelineSpecNameMessage = "spec.name must be equal to metadata.name"
)

func newCDPipeline(name string) *pipelineApi.CDPipeline {
	return &pipelineApi.CDPipeline{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec: pipelineApi.CDPipelineSpec{
			Name:               name,
			DeploymentType:     "container",
			InputDockerStreams: []string{"app-main"},
			Applications:       []string{"app"},
		},
	}
}

// Serial: createBypassingCreateRules changes the CDPipeline CRD.
var _ = Describe("CDPipeline CRD", Serial, func() {
	DescribeTable("refuses a metadata.name that is not a DNS label of at most 60 characters on create",
		func(name string) {
			Expect(createWithCleanup(newCDPipeline(name))).To(MatchError(ContainSubstring(cdPipelineNameMessage)))
		},
		Entry("a dot", "demo.v2"),
		Entry("uppercase", "Demo"),
		Entry("underscore", "demo_v2"),
		Entry("a dash at the start", "-demo"),
		Entry("a dash at the end", "demo-"),
		Entry("61 characters", strings.Repeat("a", 61)),
	)

	It("admits a metadata.name of 60 characters", func() {
		Expect(createWithCleanup(newCDPipeline(strings.Repeat("a", 60)))).To(Succeed())
	})

	It("admits an update of an existing CDPipeline whose metadata.name breaks the rule", func() {
		pipeline := newCDPipeline("demo.v2")
		createBypassingCreateRules(cdPipelineCRDName, pipeline)

		pipeline.Spec.Description = "updated"

		Expect(k8sClient.Update(ctx, pipeline)).To(Succeed())
	})

	It("refuses a spec.name other than metadata.name on create", func() {
		pipeline := newCDPipeline("demo")
		pipeline.Spec.Name = "other"

		Expect(createWithCleanup(pipeline)).To(MatchError(SatisfyAll(
			ContainSubstring("spec.name: Invalid value"),
			ContainSubstring(cdPipelineSpecNameMessage),
		)))
	})

	It("refuses an update that sets spec.name other than metadata.name", func() {
		pipeline := newCDPipeline("demo")
		Expect(createWithCleanup(pipeline)).To(Succeed())

		pipeline.Spec.Name = "other"

		Expect(k8sClient.Update(ctx, pipeline)).To(MatchError(ContainSubstring(cdPipelineSpecNameMessage)))
	})

	It("admits an update of an existing CDPipeline whose spec.name is other than metadata.name", func() {
		pipeline := newCDPipeline("demo")
		pipeline.Spec.Name = "other"
		createBypassingCreateRules(cdPipelineCRDName, pipeline)

		pipeline.Spec.Description = "updated"

		Expect(k8sClient.Update(ctx, pipeline)).To(Succeed())
	})
})
