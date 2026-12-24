package install

import (
	"context"
	"testing"
	"time"

	cpv3 "github.com/eclipse-iofog/iofog-operator/v3/apis/controlplanes/v3"
	"github.com/eclipse-iofog/iofogctl/pkg/util"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	opclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

const testNamespace = "edge"

func testControlPlane(namespace, name string) *cpv3.ControlPlane {
	return &cpv3.ControlPlane{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
}

func testKubernetes(objs ...opclient.Object) *Kubernetes {
	return &Kubernetes{
		ns:       testNamespace,
		opClient: fake.NewClientBuilder().WithScheme(initOperatorClientScheme()).WithObjects(objs...).Build(),
	}
}

func TestCheckNamespaceFree(t *testing.T) {
	ctx := context.Background()
	own := testControlPlane(testNamespace, util.GetCliCpCrName())
	other := testControlPlane(testNamespace, "from-helm")

	require.NoError(t, testKubernetes().checkNamespaceFree(ctx))
	require.NoError(t, testKubernetes(own).checkNamespaceFree(ctx))
	require.NoError(t, testKubernetes(testControlPlane("elsewhere", "from-helm")).checkNamespaceFree(ctx))
	// The operator decides which of two existing ones it manages
	require.NoError(t, testKubernetes(own, other).checkNamespaceFree(ctx))

	err := testKubernetes(other).checkNamespaceFree(ctx)
	var conflict *util.ConflictError
	require.ErrorAs(t, err, &conflict)
	require.ErrorContains(t, err, "from-helm")
}

func TestCheckNamespaceFreeWithoutCRD(t *testing.T) {
	k8s := &Kubernetes{ns: testNamespace}
	k8s.opClient = fake.NewClientBuilder().WithScheme(initOperatorClientScheme()).WithInterceptorFuncs(interceptor.Funcs{
		List: func(context.Context, opclient.WithWatch, opclient.ObjectList, ...opclient.ListOption) error {
			return &meta.NoKindMatchError{GroupKind: schema.GroupKind{Group: util.GetCliCrdGroup(), Kind: "ControlPlane"}}
		},
	}).Build()
	require.NoError(t, k8s.checkNamespaceFree(context.Background()))
}

func TestWaitControlPlaneReadyReportsRefusal(t *testing.T) {
	const reason = "Namespace edge already has the ControlPlane from-helm."
	own := testControlPlane(testNamespace, util.GetCliCpCrName())
	own.SetConditionConflict(reason)

	err := testKubernetes(own, testControlPlane(testNamespace, "from-helm")).
		waitControlPlaneReady(context.Background(), time.Minute)
	var conflict *util.ConflictError
	require.ErrorAs(t, err, &conflict)
	require.ErrorContains(t, err, reason)

	// The other one is gone and the condition is stale, so the wait goes on
	err = testKubernetes(own).waitControlPlaneReady(context.Background(), 0)
	require.ErrorContains(t, err, "Timed out")
}
