package cache_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	linstor "github.com/LINBIT/golinstor"
	"github.com/LINBIT/golinstor/cache"
	"github.com/LINBIT/golinstor/client"
	"github.com/LINBIT/golinstor/clonestatus"
)

type TestResponse struct {
	Code int
	Body any
}

type TestServer struct {
	counter   map[string]int
	responses map[string]TestResponse
}

func (t *TestServer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	req := request.Method + " " + request.URL.String()
	t.counter[req]++

	resp, ok := t.responses[req]
	if !ok {
		writer.WriteHeader(http.StatusInternalServerError)
	} else {
		writer.WriteHeader(resp.Code)
		_ = json.NewEncoder(writer).Encode(resp.Body)
	}
}

const (
	NodesRequest            = "GET /v1/nodes?cached=true&limit=0&offset=0"
	ReconnectRequest        = "PUT /v1/nodes/node1/reconnect"
	StoragePoolViewRequest  = "GET /v1/view/storage-pools?cached=true&limit=0&offset=0"
	CreateDevicePoolRequest = "POST /v1/physical-storage/node1"
)

var (
	Node1 = client.Node{
		Name: "node1",
		Props: map[string]string{
			"Aux/key1": "val1",
			"Aux/key2": "val2",
		},
		Type: linstor.ValNodeTypeStlt,
	}
	Node2 = client.Node{
		Name: "node2",
		Props: map[string]string{
			"Aux/key2": "",
			"Aux/key3": "val3",
		},
		Type: linstor.ValNodeTypeCmbd,
	}
	AllNodes = []client.Node{Node1, Node2}
)

func TestNodeCache(t *testing.T) {
	testSrv := TestServer{
		counter: make(map[string]int),
		responses: map[string]TestResponse{
			NodesRequest:     {Code: http.StatusOK, Body: AllNodes},
			ReconnectRequest: {Code: http.StatusOK},
		},
	}
	srv := httptest.NewServer(&testSrv)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	assert.NoError(t, err)

	cl, err := client.NewClient(
		client.HTTPClient(srv.Client()),
		client.BaseURL(u),
		cache.WithCaches(&cache.NodeCache{Timeout: 1 * time.Second}),
	)
	assert.NoError(t, err)

	nodes, err := cl.Nodes.GetAll(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, AllNodes, nodes)

	node1, err := cl.Nodes.Get(context.Background(), "node1")
	assert.NoError(t, err)
	assert.Equal(t, Node1, node1)

	_, err = cl.Nodes.Get(context.Background(), "node3")
	assert.Equal(t, client.NotFoundError, err)

	// Assert that the request was only sent once
	assert.Equal(t, 1, testSrv.counter[NodesRequest])

	// Invalidate cache
	err = cl.Nodes.Reconnect(context.Background(), "node1")
	assert.NoError(t, err)

	node1, err = cl.Nodes.Get(context.Background(), "node1")
	assert.NoError(t, err)
	assert.Equal(t, Node1, node1)
	assert.Equal(t, 2, testSrv.counter[NodesRequest])

	// Wait for cache time out to be reached
	time.Sleep(1*time.Second + 100*time.Millisecond)
	node1, err = cl.Nodes.Get(context.Background(), "node1")
	assert.NoError(t, err)
	assert.Equal(t, Node1, node1)
	assert.Equal(t, 3, testSrv.counter[NodesRequest])
}

func TestNodeCacheCreateDevicePool(t *testing.T) {
	pool1 := client.StoragePool{StoragePoolName: "pool1", NodeName: "node1"}

	testSrv := TestServer{
		counter: make(map[string]int),
		responses: map[string]TestResponse{
			StoragePoolViewRequest:  {Code: http.StatusOK, Body: []client.StoragePool{pool1}},
			CreateDevicePoolRequest: {Code: http.StatusOK},
		},
	}
	srv := httptest.NewServer(&testSrv)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	assert.NoError(t, err)

	cl, err := client.NewClient(
		client.HTTPClient(srv.Client()),
		client.BaseURL(u),
		cache.WithCaches(&cache.NodeCache{Timeout: 1 * time.Minute}),
	)
	assert.NoError(t, err)

	pools, err := cl.Nodes.GetStoragePoolView(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, []client.StoragePool{pool1}, pools)
	assert.Equal(t, 1, testSrv.counter[StoragePoolViewRequest])

	// Creating a device pool invalidates the storage pool cache, as the
	// request may also create a storage pool
	err = cl.Nodes.CreateDevicePool(context.Background(), "node1", client.PhysicalStorageCreate{
		ProviderKind:    client.LVM,
		DevicePaths:     []string{"/dev/sda"},
		WithStoragePool: client.PhysicalStorageStoragePoolCreate{Name: "pool2"},
	})
	assert.NoError(t, err)

	_, err = cl.Nodes.GetStoragePoolView(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 2, testSrv.counter[StoragePoolViewRequest])
}

func TestNodeCachePropsFiltering(t *testing.T) {
	testSrv := TestServer{
		counter: make(map[string]int),
		responses: map[string]TestResponse{
			NodesRequest:     {Code: http.StatusOK, Body: AllNodes},
			ReconnectRequest: {Code: http.StatusOK},
		},
	}
	srv := httptest.NewServer(&testSrv)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	assert.NoError(t, err)

	cl, err := client.NewClient(
		client.HTTPClient(srv.Client()),
		client.BaseURL(u),
		cache.WithCaches(&cache.NodeCache{Timeout: 1 * time.Second}),
	)
	assert.NoError(t, err)

	// Filtering by presence of key
	nodes, err := cl.Nodes.GetAll(context.Background(), &client.ListOpts{Prop: []string{"Aux/key2"}})
	assert.NoError(t, err)
	assert.Equal(t, AllNodes, nodes)

	// Filtering by presence of key only on one node
	nodes, err = cl.Nodes.GetAll(context.Background(), &client.ListOpts{Prop: []string{"Aux/key3"}})
	assert.NoError(t, err)
	assert.Equal(t, []client.Node{Node2}, nodes)

	// Filtering by presence of key on no node
	nodes, err = cl.Nodes.GetAll(context.Background(), &client.ListOpts{Prop: []string{"Aux/other"}})
	assert.NoError(t, err)
	assert.Empty(t, nodes)

	// Filtering by presence of specific key=value
	nodes, err = cl.Nodes.GetAll(context.Background(), &client.ListOpts{Prop: []string{"Aux/key2=val2"}})
	assert.NoError(t, err)
	assert.Equal(t, []client.Node{Node1}, nodes)

	// Filtering by presence of specific key=""
	nodes, err = cl.Nodes.GetAll(context.Background(), &client.ListOpts{Prop: []string{"Aux/key2="}})
	assert.NoError(t, err)
	assert.Equal(t, []client.Node{Node2}, nodes)
}

func TestResourceCacheClone(t *testing.T) {
	const (
		resourceViewRequest = "GET /v1/view/resources?cached=true&limit=0&offset=0"
		cloneRequest        = "POST /v1/resource-definitions/src/clone"
		cloneStatusRequest  = "GET /v1/resource-definitions/src/clone/dst"
	)

	srcRes := client.ResourceWithVolumes{Resource: client.Resource{Name: "src", NodeName: "node1"}}
	dstRes := client.ResourceWithVolumes{Resource: client.Resource{Name: "dst", NodeName: "node1"}}

	testSrv := TestServer{
		counter: make(map[string]int),
		responses: map[string]TestResponse{
			resourceViewRequest: {Code: http.StatusOK, Body: []client.ResourceWithVolumes{srcRes}},
			cloneRequest:        {Code: http.StatusCreated, Body: client.ResourceDefinitionCloneStarted{}},
			cloneStatusRequest:  {Code: http.StatusOK, Body: client.ResourceDefinitionCloneStatus{Status: clonestatus.Cloning}},
		},
	}
	srv := httptest.NewServer(&testSrv)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	assert.NoError(t, err)

	cl, err := client.NewClient(
		client.HTTPClient(srv.Client()),
		client.BaseURL(u),
		cache.WithCaches(&cache.ResourceCache{Timeout: 1 * time.Minute}),
	)
	assert.NoError(t, err)

	_, err = cl.ResourceDefinitions.Clone(context.Background(), "src", client.ResourceDefinitionCloneRequest{Name: "dst"})
	assert.NoError(t, err)

	// The clone is still running: the resource view is cached without the new resource.
	ress, err := cl.Resources.GetAll(context.Background(), "dst")
	assert.NoError(t, err)
	assert.Empty(t, ress)

	status, err := cl.ResourceDefinitions.CloneStatus(context.Background(), "src", "dst")
	assert.NoError(t, err)
	assert.Equal(t, clonestatus.Cloning, status.Status)

	_, err = cl.Resources.GetAll(context.Background(), "dst")
	assert.NoError(t, err)
	assert.Equal(t, 1, testSrv.counter[resourceViewRequest])

	testSrv.responses[resourceViewRequest] = TestResponse{Code: http.StatusOK, Body: []client.ResourceWithVolumes{srcRes, dstRes}}
	testSrv.responses[cloneStatusRequest] = TestResponse{Code: http.StatusOK, Body: client.ResourceDefinitionCloneStatus{Status: clonestatus.Complete}}

	status, err = cl.ResourceDefinitions.CloneStatus(context.Background(), "src", "dst")
	assert.NoError(t, err)
	assert.Equal(t, clonestatus.Complete, status.Status)

	ress, err = cl.Resources.GetAll(context.Background(), "dst")
	assert.NoError(t, err)
	assert.Equal(t, []client.Resource{dstRes.Resource}, ress)
	assert.Equal(t, 2, testSrv.counter[resourceViewRequest])
}

func TestResourceCacheInvalidation(t *testing.T) {
	const (
		resourceViewRequest = "GET /v1/view/resources?cached=true&limit=0&offset=0"
		snapshotViewRequest = "GET /v1/view/snapshots?cached=true&limit=0&offset=0"
	)

	testcases := []struct {
		name                 string
		request              string
		call                 func(cl *client.Client) error
		response             *TestResponse
		expectSnapshotReload bool
	}{
		{
			name:    "truncate",
			request: "DELETE /v1/resource-definitions/res/resources?delete_empty_resource_definition=true",
			call: func(cl *client.Client) error {
				return cl.ResourceDefinitions.Truncate(context.Background(), "res", &client.ResourceDefinitionTruncateOpts{DeleteEmptyResourceDefinition: true})
			},
		},
		{
			name:    "cbt-session-start",
			request: "POST /v1/resource-definitions/res/snapshots/snap/cbt-session",
			call: func(cl *client.Client) error {
				_, err := cl.Resources.StartCbtSession(context.Background(), "res", "snap", "node1")
				return err
			},
			response: &TestResponse{
				Code: http.StatusCreated,
				Body: client.CbtSession{ResourceName: "cbt-res-snap", Node: "node1", CbtId: "A53B547A6589E9D2"},
			},
			expectSnapshotReload: true,
		},
		{
			name:    "cbt-session-finish",
			request: "DELETE /v1/resource-definitions/res/snapshots/snap/cbt-session",
			call: func(cl *client.Client) error {
				return cl.Resources.FinishCbtSession(context.Background(), "res", "snap")
			},
			expectSnapshotReload: true,
		},
		{
			name:    "node-lost",
			request: "DELETE /v1/nodes/node1/lost",
			call: func(cl *client.Client) error {
				return cl.Nodes.Lost(context.Background(), "node1")
			},
			expectSnapshotReload: true,
		},
		{
			name:    "node-delete",
			request: "DELETE /v1/nodes/node1",
			call: func(cl *client.Client) error {
				return cl.Nodes.Delete(context.Background(), "node1")
			},
			expectSnapshotReload: true,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			response := TestResponse{Code: http.StatusOK}
			if tc.response != nil {
				response = *tc.response
			}
			testSrv := TestServer{
				counter: make(map[string]int),
				responses: map[string]TestResponse{
					resourceViewRequest: {Code: http.StatusOK, Body: []client.ResourceWithVolumes{{Resource: client.Resource{Name: "res", NodeName: "node1"}}}},
					snapshotViewRequest: {Code: http.StatusOK, Body: []client.Snapshot{{Name: "snap", ResourceName: "res", Nodes: []string{"node1"}}}},
					tc.request:          response,
				},
			}
			srv := httptest.NewServer(&testSrv)
			defer srv.Close()

			u, err := url.Parse(srv.URL)
			assert.NoError(t, err)

			cl, err := client.NewClient(
				client.HTTPClient(srv.Client()),
				client.BaseURL(u),
				cache.WithCaches(&cache.ResourceCache{Timeout: 1 * time.Minute}),
			)
			assert.NoError(t, err)

			_, err = cl.Resources.GetAll(context.Background(), "res")
			assert.NoError(t, err)
			_, err = cl.Resources.GetSnapshots(context.Background(), "res")
			assert.NoError(t, err)

			assert.NoError(t, tc.call(cl))
			assert.Equal(t, 1, testSrv.counter[tc.request])

			_, err = cl.Resources.GetAll(context.Background(), "res")
			assert.NoError(t, err)
			_, err = cl.Resources.GetSnapshots(context.Background(), "res")
			assert.NoError(t, err)

			assert.Equal(t, 2, testSrv.counter[resourceViewRequest])
			expectedSnapshotRequests := 1
			if tc.expectSnapshotReload {
				expectedSnapshotRequests = 2
			}
			assert.Equal(t, expectedSnapshotRequests, testSrv.counter[snapshotViewRequest])
		})
	}
}
