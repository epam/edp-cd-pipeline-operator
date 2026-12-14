package webhook

import (
	"slices"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	cdPipelineCRDName = "cdpipelines.v2.edp.epam.com"
	stageCRDName      = "stages.v2.edp.epam.com"
)

// createWithCleanup creates obj. On success, obj is deleted after the spec.
func createWithCleanup(obj client.Object) error {
	if err := k8sClient.Create(ctx, obj); err != nil {
		return err
	}

	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).To(Succeed())
	})

	return nil
}

const (
	crdSyncTimeout = 10 * time.Second
	crdSyncPolling = 100 * time.Millisecond
)

// createBypassingCreateRules creates obj while the create-only rules (optionalOldSelf) of the CRD are removed.
// The CRD is restored before return, or after the spec if the spec fails first. obj is deleted after the spec.
// obj must break a create-only rule.
func createBypassingCreateRules(crdName string, obj client.Object) {
	key := client.ObjectKey{Name: crdName}

	crd := &apiextensionsv1.CustomResourceDefinition{}
	Expect(k8sClient.Get(ctx, key, crd)).To(Succeed())

	original := crd.Spec.DeepCopy()
	restored := false

	restore := func() {
		if restored {
			return
		}

		Expect(updateCRDSpec(key, func(spec *apiextensionsv1.CustomResourceDefinitionSpec) {
			*spec = *original
		})).To(Succeed())

		// Dry-run create of obj: Invalid while the rules apply.
		Eventually(func() bool {
			probe, ok := obj.DeepCopyObject().(client.Object)
			Expect(ok).To(BeTrue())
			probe.SetResourceVersion("")

			return apierrors.IsInvalid(k8sClient.Create(ctx, probe, client.DryRunAll))
		}).WithTimeout(crdSyncTimeout).WithPolling(crdSyncPolling).Should(BeTrue())

		restored = true
	}

	DeferCleanup(restore)

	Expect(updateCRDSpec(key, func(spec *apiextensionsv1.CustomResourceDefinitionSpec) {
		for i := range spec.Versions {
			removeCreateRules(spec.Versions[i].Schema.OpenAPIV3Schema)
		}
	})).To(Succeed())

	Eventually(func() error {
		return createWithCleanup(obj)
	}).WithTimeout(crdSyncTimeout).WithPolling(crdSyncPolling).Should(Succeed())

	restore()
}

func updateCRDSpec(key client.ObjectKey, mutate func(*apiextensionsv1.CustomResourceDefinitionSpec)) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		crd := &apiextensionsv1.CustomResourceDefinition{}
		if err := k8sClient.Get(ctx, key, crd); err != nil {
			return err
		}

		mutate(&crd.Spec)

		return k8sClient.Update(ctx, crd)
	})
}

func removeCreateRules(s *apiextensionsv1.JSONSchemaProps) {
	s.XValidations = slices.DeleteFunc(s.XValidations, func(r apiextensionsv1.ValidationRule) bool {
		return ptr.Deref(r.OptionalOldSelf, false)
	})

	for k, p := range s.Properties {
		removeCreateRules(&p)
		s.Properties[k] = p
	}
}
