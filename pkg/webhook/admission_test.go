package webhook

import (
	"context"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	ctrlwebhook "sigs.k8s.io/controller-runtime/pkg/webhook"

	pipelineApi "github.com/epam/edp-cd-pipeline-operator/v2/api/v1"
)

var _ = Describe("validation webhooks behind the API server", Ordered, func() {
	const (
		updateDenied = "resource contains label that protects it from modification"
		deleteDenied = "resource contains label that protects it from deletion"
		syncTimeout  = 30 * time.Second
	)

	protect := func(obj client.Object, protection string) {
		obj.SetLabels(map[string]string{protectedLabel: protection})
	}

	newOrderedStage := func(name string, order int) *pipelineApi.Stage {
		stage := newStage("admission", name)
		stage.Name = name
		stage.Spec.Namespace = name + "-ns"
		stage.Spec.Order = order

		return stage
	}

	BeforeAll(func() {
		options := envtest.WebhookInstallOptions{
			Paths: []string{filepath.Join("..", "..", "config", "webhook", "manifests.yaml")},
		}
		DeferCleanup(options.Cleanup)
		Expect(options.PrepWithoutInstalling()).To(Succeed())
		Expect(options.ValidatingWebhooks).To(HaveLen(1))

		config := options.ValidatingWebhooks[0]
		Expect(config.Webhooks).To(HaveLen(2))

		for i := range config.Webhooks {
			// Fail makes the API server refuse a request that the handler does not answer.
			Expect(config.Webhooks[i].FailurePolicy).To(HaveValue(Equal(admissionv1.Fail)))

			rule := &config.Webhooks[i].Rules[0]
			// The manifest has no CREATE for CDPipeline.
			if config.Webhooks[i].Name == "cdpipeline.epam.com" {
				rule.Operations = append(rule.Operations, admissionv1.Create)
			}

			Expect(rule.Operations).To(ConsistOf(admissionv1.Create, admissionv1.Update, admissionv1.Delete))
		}

		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme:  k8sClient.Scheme(),
			Metrics: metricsserver.Options{BindAddress: "0"},
			WebhookServer: ctrlwebhook.NewServer(ctrlwebhook.Options{
				Host:    options.LocalServingHost,
				Port:    options.LocalServingPort,
				CertDir: options.LocalServingCertDir,
			}),
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(RegisterValidationWebHook(mgr)).To(Succeed())

		mgrCtx, stop := context.WithCancel(ctx)
		stopped := make(chan error, 1)

		go func() { stopped <- mgr.Start(mgrCtx) }()

		DeferCleanup(func() {
			stop()
			Expect(<-stopped).To(Succeed())
		})

		probes := []client.Object{newCDPipeline("probe"), newOrderedStage("probe", 9)}

		for _, probe := range probes {
			protect(probe, deleteOperation)
			Expect(createWithCleanup(probe)).To(Succeed())
		}

		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, config))).To(Succeed())

			// The API server drops the webhooks with a delay.
			for _, probe := range probes {
				Eventually(k8sClient.Delete).WithArguments(ctx, probe, client.DryRunAll).
					WithTimeout(syncTimeout).Should(Succeed())
			}
		})
		Expect(options.Install(cfg)).To(Succeed())

		for _, probe := range probes {
			Eventually(k8sClient.Delete).WithArguments(ctx, probe, client.DryRunAll).
				WithTimeout(syncTimeout).Should(MatchError(ContainSubstring(deleteDenied)))
		}
	})

	DescribeTable("answer a create, an update and a delete",
		func(open, protected client.Object, changeSpec func(client.Object)) {
			By("allowing the requests for an object without protection")

			Expect(k8sClient.Create(ctx, open)).To(Succeed())
			changeSpec(open)
			Expect(k8sClient.Update(ctx, open)).To(Succeed())
			Expect(k8sClient.Delete(ctx, open)).To(Succeed())

			By("refusing the update and the delete of a protected object")

			protect(protected, updateOperation+"-"+deleteOperation)
			Expect(k8sClient.Create(ctx, protected)).To(Succeed())
			changeSpec(protected)
			Expect(k8sClient.Update(ctx, protected)).To(MatchError(ContainSubstring(updateDenied)))
			Expect(k8sClient.Delete(ctx, protected)).To(MatchError(ContainSubstring(deleteDenied)))

			By("allowing the removal of the protection")

			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(protected), protected)).To(Succeed())
			protected.SetLabels(nil)
			Expect(k8sClient.Update(ctx, protected)).To(Succeed())
			Expect(k8sClient.Delete(ctx, protected)).To(Succeed())
		},
		Entry("CDPipeline",
			newCDPipeline("open"), newCDPipeline("protected"),
			func(obj client.Object) { obj.(*pipelineApi.CDPipeline).Spec.Description = "changed" },
		),
		// Two orders: the cache of the manager can still have the first Stage after its delete.
		Entry("Stage",
			newOrderedStage("open", 5), newOrderedStage("protected", 6),
			func(obj client.Object) { obj.(*pipelineApi.Stage).Spec.Description = "changed" },
		),
	)

	It("refuse a Stage create and a Stage update with an order that the CDPipeline already uses", func() {
		const orderDenied = "order 0 is already used in CDPipeline admission Stage first"

		Expect(createWithCleanup(newOrderedStage("first", 0))).To(Succeed())

		// The webhook reads the Stages from the cache of the manager.
		Eventually(func() error {
			return k8sClient.Create(ctx, newOrderedStage("second", 0), client.DryRunAll)
		}).WithTimeout(syncTimeout).Should(MatchError(ContainSubstring(orderDenied)))

		second := newOrderedStage("second", 1)
		Expect(createWithCleanup(second)).To(Succeed())

		second.Spec.Order = 0
		Expect(k8sClient.Update(ctx, second)).To(MatchError(ContainSubstring(orderDenied)))
	})
})
