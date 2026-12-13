package webhook

import (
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
