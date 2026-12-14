package webhook

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pipelineApi "github.com/epam/edp-cd-pipeline-operator/v2/api/v1"
)

var _ = Describe("Stage CRD", func() {
	var stage *pipelineApi.Stage

	BeforeEach(func() {
		stage = &pipelineApi.Stage{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "pipeline-qa-", Namespace: "default"},
			Spec: pipelineApi.StageSpec{
				Name:        "qa",
				CdPipeline:  "pipeline",
				Namespace:   "pipeline-qa-ns",
				TriggerType: pipelineApi.TriggerTypeManual,
				QualityGates: []pipelineApi.QualityGate{
					{QualityGateType: "manual", StepName: "approve"},
				},
			},
		}
		Expect(k8sClient.Create(ctx, stage)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, stage))).To(Succeed())
		})
	})

	It("refuses a change of spec.name", func() {
		stage.Spec.Name = "uat"

		err := k8sClient.Update(ctx, stage)
		Expect(err).To(MatchError(ContainSubstring("Value is immutable")))
	})

	It("admits a change of another field", func() {
		stage.Spec.Description = "QA environment"

		Expect(k8sClient.Update(ctx, stage)).To(Succeed())
	})
})

const (
	stageNameMessage   = "spec.name must be a DNS label"
	stageLengthMessage = "spec.cdPipeline, '-' and spec.name together must be at most 63 characters"
)

func newStage(cdPipeline, name string) *pipelineApi.Stage {
	return &pipelineApi.Stage{
		ObjectMeta: metav1.ObjectMeta{GenerateName: "stage-", Namespace: "default"},
		Spec: pipelineApi.StageSpec{
			Name:        name,
			CdPipeline:  cdPipeline,
			Namespace:   "stage-ns",
			TriggerType: pipelineApi.TriggerTypeManual,
			QualityGates: []pipelineApi.QualityGate{
				{QualityGateType: "manual", StepName: "approve"},
			},
		},
	}
}

// Serial: createBypassingCreateRules changes the Stage CRD.
var _ = Describe("Stage CRD name rules", Serial, func() {
	DescribeTable("refuses a spec.name that is not a DNS label on create",
		func(name string) {
			Expect(createWithCleanup(newStage("demo", name))).To(MatchError(ContainSubstring(stageNameMessage)))
		},
		Entry("a dot", "qa.1"),
		Entry("uppercase", "QA"),
		Entry("underscore", "q_a"),
		Entry("a dash at the start", "-qa"),
		Entry("a dash at the end", "qa-"),
	)

	It("admits a spec.name with a dash and a digit", func() {
		Expect(createWithCleanup(newStage("demo", "qa-1"))).To(Succeed())
	})

	It("admits an update of an existing Stage whose spec.name is not a DNS label", func() {
		stage := newStage("demo", "qa.1")
		createBypassingCreateRules(stageCRDName, stage)

		stage.Spec.Description = "updated"

		Expect(k8sClient.Update(ctx, stage)).To(Succeed())
	})

	DescribeTable("refuses a <cdPipeline>-<spec.name> longer than 63 characters on create",
		func(cdPipelineLen, nameLen int) {
			stage := newStage(strings.Repeat("p", cdPipelineLen), strings.Repeat("s", nameLen))

			Expect(createWithCleanup(stage)).To(MatchError(SatisfyAll(
				ContainSubstring("spec.name: Invalid value"),
				ContainSubstring(stageLengthMessage),
			)))
		},
		Entry("CDPipeline of 60 and Stage of 3", 60, 3),
		Entry("CDPipeline of 15 and Stage of 48", 15, 48),
	)

	It("refuses an update that makes <cdPipeline>-<spec.name> longer than 63 characters", func() {
		stage := newStage("demo", "qa")
		Expect(createWithCleanup(stage)).To(Succeed())

		stage.Spec.CdPipeline = strings.Repeat("p", 61)

		Expect(k8sClient.Update(ctx, stage)).To(MatchError(ContainSubstring(stageLengthMessage)))
	})

	DescribeTable("admits a <cdPipeline>-<spec.name> of 63 characters",
		func(cdPipelineLen, nameLen int) {
			stage := newStage(strings.Repeat("p", cdPipelineLen), strings.Repeat("s", nameLen))

			Expect(createWithCleanup(stage)).To(Succeed())
		},
		Entry("CDPipeline of 60 and Stage of 2", 60, 2),
		Entry("CDPipeline of 15 and Stage of 47", 15, 47),
	)

	It("admits an update of an existing Stage whose <cdPipeline>-<spec.name> is longer than 63 characters", func() {
		stage := newStage(strings.Repeat("p", 60), "qa1")
		createBypassingCreateRules(stageCRDName, stage)

		stage.Spec.Description = "updated"

		Expect(k8sClient.Update(ctx, stage)).To(Succeed())
	})
})
