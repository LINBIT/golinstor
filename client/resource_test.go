package client_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	linstor "github.com/LINBIT/golinstor"
	"github.com/LINBIT/golinstor/client"
	"github.com/LINBIT/golinstor/devicelayerkind"
)

func TestParse(t *testing.T) {
	no := false

	testcases := []struct {
		response string
		actual   interface{}
		expected interface{}
	}{
		{
			response: `{"name":"pvc-b5be6893-9892-4278-b2da-51a060fc4624","node_name":"demo1.linstor-days.at.linbit.com","props":{"StorPoolName":"thinpool"},"layer_object":{"children":[{"type":"STORAGE","storage":{"storage_volumes":[{"volume_number":0,"device_path":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":516096,"usable_size_kib":516096,"disk_state":"[]"}]}}],"type":"DRBD","drbd":{"drbd_resource_definition":{"peer_slots":7,"al_stripes":1,"al_stripe_size_kib":32,"port":7000,"transport_type":"IP","secret":"bNvYcSbPFPpbHZ9Gtq00","down":false},"node_id":0,"peer_slots":7,"al_stripes":1,"al_size":32,"drbd_volumes":[{"drbd_volume_definition":{"volume_number":0,"minor_number":1000},"device_path":"/dev/drbd1000","backing_device":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":512148,"usable_size_kib":512000}],"connections":{"demo2.linstor-days.at.linbit.com":{"connected":true,"message":"Connected"},"demo3.linstor-days.at.linbit.com":{"connected":false,"message":"Connecting"}},"promotion_score":10101,"may_promote":true}},"state":{"in_use":false},"uuid":"78f0d7fe-2b4d-4d5b-afb4-e1b1450c70cb","create_timestamp":1622636098831}`,
			actual:   &client.Resource{},
			expected: &client.Resource{
				Name:     "pvc-b5be6893-9892-4278-b2da-51a060fc4624",
				NodeName: "demo1.linstor-days.at.linbit.com",
				Props: map[string]string{
					"StorPoolName": "thinpool",
				},
				LayerObject: &client.ResourceLayer{
					Children: []client.ResourceLayer{
						{
							Type: devicelayerkind.Storage,
							Storage: &client.StorageResource{
								StorageVolumes: []client.StorageVolume{
									{
										VolumeNumber:     0,
										DevicePath:       "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
										AllocatedSizeKib: 516096,
										UsableSizeKib:    516096,
										DiskState:        "[]",
									},
								},
							},
						},
					},
					Type: devicelayerkind.Drbd,
					Drbd: &client.DrbdResource{
						DrbdResourceDefinition: client.DrbdResourceDefinitionLayer{
							PeerSlots:     7,
							AlStripes:     1,
							Port:          7000,
							TransportType: "IP",
							Secret:        "bNvYcSbPFPpbHZ9Gtq00",
						},
						DrbdVolumes: []client.DrbdVolume{
							{
								DrbdVolumeDefinition: client.DrbdVolumeDefinition{
									ResourceNameSuffix: "",
									VolumeNumber:       0,
									MinorNumber:        1000,
								},
								DevicePath:       "/dev/drbd1000",
								BackingDevice:    "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
								MetaDisk:         "",
								AllocatedSizeKib: 512148,
								UsableSizeKib:    512000,
								DiskState:        "",
								ExtMetaStorPool:  "",
							},
						},
						Connections: map[string]client.DrbdConnection{
							"demo2.linstor-days.at.linbit.com": {
								Connected: true,
								Message:   "Connected",
							},
							"demo3.linstor-days.at.linbit.com": {
								Connected: false,
								Message:   "Connecting",
							},
						},
						PeerSlots:      7,
						AlStripes:      1,
						AlSize:         32,
						PromotionScore: 10101,
						MayPromote:     true,
					},
				},
				State: &client.ResourceState{
					InUse: &no,
				},
				Uuid:            "78f0d7fe-2b4d-4d5b-afb4-e1b1450c70cb",
				CreateTimestamp: &client.TimeStampMs{Time: time.Unix(1622636098, 831_000_000)},
			},
		},
		{
			response: `{"name":"pvc-b5be6893-9892-4278-b2da-51a060fc4624","node_name":"demo1.linstor-days.at.linbit.com","props":{"StorPoolName":"thinpool"},"layer_object":{"children":[{"type":"STORAGE","storage":{"storage_volumes":[{"volume_number":0,"device_path":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":516096,"usable_size_kib":516096,"disk_state":"[]"}]}}],"type":"DRBD","drbd":{"drbd_resource_definition":{"peer_slots":7,"al_stripes":1,"al_stripe_size_kib":32,"port":7000,"transport_type":"IP","secret":"bNvYcSbPFPpbHZ9Gtq00","down":false},"node_id":0,"peer_slots":7,"al_stripes":1,"al_size":32,"drbd_volumes":[{"drbd_volume_definition":{"volume_number":0,"minor_number":1000},"device_path":"/dev/drbd1000","backing_device":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":512148,"usable_size_kib":512000}],"connections":{"demo2.linstor-days.at.linbit.com":{"connected":true,"message":"Connected"},"demo3.linstor-days.at.linbit.com":{"connected":false,"message":"Connecting"}},"promotion_score":10101,"may_promote":true}},"uuid":"78f0d7fe-2b4d-4d5b-afb4-e1b1450c70cb","create_timestamp":1622636098831,"volumes":[{"volume_number":0,"storage_pool_name":"thinpool","provider_kind":"LVM_THIN","device_path":"/dev/drbd1000","allocated_size_kib":206,"state":{"disk_state":"UpToDate"},"layer_data_list":[{"type":"DRBD","data":{"drbd_volume_definition":{"volume_number":0,"minor_number":1000},"device_path":"/dev/drbd1000","backing_device":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":512148,"usable_size_kib":512000}},{"type":"STORAGE","data":{"volume_number":0,"device_path":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":516096,"usable_size_kib":516096,"disk_state":"[]"}}],"uuid":"03b8ffd6-dbef-4745-87a0-46b4f8459e1e"}]}`,
			actual:   &client.ResourceWithVolumes{},
			expected: &client.ResourceWithVolumes{
				Resource: client.Resource{
					Name:     "pvc-b5be6893-9892-4278-b2da-51a060fc4624",
					NodeName: "demo1.linstor-days.at.linbit.com",
					Props: map[string]string{
						"StorPoolName": "thinpool",
					},
					LayerObject: &client.ResourceLayer{
						Children: []client.ResourceLayer{
							{
								Type: devicelayerkind.Storage,
								Storage: &client.StorageResource{
									StorageVolumes: []client.StorageVolume{
										{
											VolumeNumber:     0,
											DevicePath:       "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
											AllocatedSizeKib: 516096,
											UsableSizeKib:    516096,
											DiskState:        "[]",
										},
									},
								},
							},
						},
						Type: devicelayerkind.Drbd,
						Drbd: &client.DrbdResource{
							DrbdResourceDefinition: client.DrbdResourceDefinitionLayer{
								PeerSlots:     7,
								AlStripes:     1,
								Port:          7000,
								TransportType: "IP",
								Secret:        "bNvYcSbPFPpbHZ9Gtq00",
							},
							DrbdVolumes: []client.DrbdVolume{
								{
									DrbdVolumeDefinition: client.DrbdVolumeDefinition{
										ResourceNameSuffix: "",
										VolumeNumber:       0,
										MinorNumber:        1000,
									},
									DevicePath:       "/dev/drbd1000",
									BackingDevice:    "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
									MetaDisk:         "",
									AllocatedSizeKib: 512148,
									UsableSizeKib:    512000,
									DiskState:        "",
									ExtMetaStorPool:  "",
								},
							},
							Connections: map[string]client.DrbdConnection{
								"demo2.linstor-days.at.linbit.com": {
									Connected: true,
									Message:   "Connected",
								},
								"demo3.linstor-days.at.linbit.com": {
									Connected: false,
									Message:   "Connecting",
								},
							},
							PeerSlots:      7,
							AlStripes:      1,
							AlSize:         32,
							PromotionScore: 10101,
							MayPromote:     true,
						},
					},
					Uuid: "78f0d7fe-2b4d-4d5b-afb4-e1b1450c70cb",
				},
				CreateTimestamp: &client.TimeStampMs{Time: time.Unix(1622636098, 831_000_000)},
				Volumes: []client.Volume{
					{
						StoragePoolName:  "thinpool",
						ProviderKind:     client.LVM_THIN,
						DevicePath:       "/dev/drbd1000",
						AllocatedSizeKib: 206,
						State: client.VolumeState{
							DiskState: "UpToDate",
						},
						LayerDataList: []client.VolumeLayer{
							{
								Type: devicelayerkind.Drbd,
								Data: &client.DrbdVolume{
									DrbdVolumeDefinition: client.DrbdVolumeDefinition{
										MinorNumber: 1000,
									},
									DevicePath:       "/dev/drbd1000",
									BackingDevice:    "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
									AllocatedSizeKib: 512148,
									UsableSizeKib:    512000,
								},
							},
							{
								Type: devicelayerkind.Storage,
								Data: &client.StorageVolume{
									DevicePath:       "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
									AllocatedSizeKib: 516096,
									UsableSizeKib:    516096,
									DiskState:        "[]",
								},
							},
						},
						Uuid: "03b8ffd6-dbef-4745-87a0-46b4f8459e1e",
					},
				},
			},
		},
		{
			response: `{"volume_number":0,"storage_pool_name":"thinpool","provider_kind":"LVM_THIN","device_path":"/dev/drbd1000","allocated_size_kib":206,"state":{"disk_state":"UpToDate"},"layer_data_list":[{"type":"DRBD","data":{"drbd_volume_definition":{"volume_number":0,"minor_number":1000},"device_path":"/dev/drbd1000","backing_device":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":512148,"usable_size_kib":512000}},{"type":"STORAGE","data":{"volume_number":0,"device_path":"/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000","allocated_size_kib":516096,"usable_size_kib":516096,"disk_state":"[]"}}],"uuid":"03b8ffd6-dbef-4745-87a0-46b4f8459e1e"}`,
			actual:   &client.Volume{},
			expected: &client.Volume{
				StoragePoolName:  "thinpool",
				ProviderKind:     client.LVM_THIN,
				DevicePath:       "/dev/drbd1000",
				AllocatedSizeKib: 206,
				State: client.VolumeState{
					DiskState: "UpToDate",
				},
				LayerDataList: []client.VolumeLayer{
					{
						Type: devicelayerkind.Drbd,
						Data: &client.DrbdVolume{
							DrbdVolumeDefinition: client.DrbdVolumeDefinition{
								MinorNumber: 1000,
							},
							DevicePath:       "/dev/drbd1000",
							BackingDevice:    "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
							AllocatedSizeKib: 512148,
							UsableSizeKib:    512000,
						},
					},
					{
						Type: devicelayerkind.Storage,
						Data: &client.StorageVolume{
							DevicePath:       "/dev/linstor_thinpool/pvc-b5be6893-9892-4278-b2da-51a060fc4624_00000",
							AllocatedSizeKib: 516096,
							UsableSizeKib:    516096,
							DiskState:        "[]",
						},
					},
				},
				Uuid: "03b8ffd6-dbef-4745-87a0-46b4f8459e1e",
			},
		},
		{
			response: `{"resource_name":"cbt-res-snap","node":"node1","cbt_id":"A53B547A6589E9D2","volumes":[{"volume_number":0,"device_path":"/dev/drbd1001","volume_size":1073741824}]}`,
			actual:   &client.CbtSession{},
			expected: &client.CbtSession{
				ResourceName: "cbt-res-snap",
				Node:         "node1",
				CbtId:        "A53B547A6589E9D2",
				Volumes:      []client.CbtSessionVolume{{VolumeNumber: 0, DevicePath: "/dev/drbd1001", VolumeSize: 1073741824}},
			},
		},
		{
			response: `{"base_cbt_id":"7C2E19B04D8A3F65","since":"2026-10-29T11:49:43Z","volume_size":1073741824,"extents":[{"start":0,"length":65536,"dirty":true,"zero":false},{"start":65536,"length":1048576,"dirty":false,"zero":true}],"next_offset":1114112}`,
			actual:   &client.CbtExtents{},
			expected: &client.CbtExtents{
				BaseCbtId:  "7C2E19B04D8A3F65",
				Since:      "2026-10-29T11:49:43Z",
				VolumeSize: 1073741824,
				Extents: []client.CbtExtent{
					{Start: 0, Length: 65536, Dirty: true},
					{Start: 65536, Length: 1048576, Zero: true},
				},
				NextOffset: 1114112,
			},
		},
		{
			// The last page in mode zero.
			response: `{"volume_size":1073741824,"extents":[{"start":1114112,"length":1072627712,"zero":true}]}`,
			actual:   &client.CbtExtents{},
			expected: &client.CbtExtents{
				VolumeSize: 1073741824,
				Extents:    []client.CbtExtent{{Start: 1114112, Length: 1072627712, Zero: true}},
			},
		},
		{
			// The server leaves an empty list out.
			response: `{"volume_size":1073741824}`,
			actual:   &client.CbtExtents{},
			expected: &client.CbtExtents{VolumeSize: 1073741824},
		},
	}

	t.Parallel()
	for i := range testcases {
		tcase := &testcases[i]
		t.Run(reflect.TypeOf(tcase.expected).Name(), func(t *testing.T) {
			err := json.NewDecoder(strings.NewReader(tcase.response)).Decode(tcase.actual)
			if !assert.NoError(t, err) {
				t.FailNow()
			}

			assert.Equal(t, tcase.expected, tcase.actual)
		})
	}
}

func TestCbtRequests(t *testing.T) {
	var requests []string
	var startBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.String())
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			startBody = strings.TrimSpace(string(body))
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"resource_name":"cbt-res-snap","node":"node1","cbt_id":"A53B547A6589E9D2","volumes":[]}`))
			return
		}
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	cl, err := client.NewClient(client.HTTPClient(srv.Client()), client.BaseURL(u))
	require.NoError(t, err)

	session, err := cl.Resources.StartCbtSession(t.Context(), "res", "snap", "node1")
	assert.NoError(t, err)
	assert.Equal(t, "A53B547A6589E9D2", session.CbtId)
	_, err = cl.Resources.GetCbtSession(t.Context(), "res", "snap")
	assert.NoError(t, err)
	_, err = cl.Resources.GetCbtExtents(t.Context(), "res", "snap", 0)
	assert.NoError(t, err)
	_, err = cl.Resources.GetCbtExtents(t.Context(), "res", "snap", 1, &client.CbtExtentsOpts{StartOffset: 1114112, MaxExtents: 100, Mode: client.CbtExtentsModeZero})
	assert.NoError(t, err)
	assert.NoError(t, cl.Resources.FinishCbtSession(t.Context(), "res", "snap"))

	assert.Equal(t, []string{
		"POST /v1/resource-definitions/res/snapshots/snap/cbt-session",
		"GET /v1/resource-definitions/res/snapshots/snap/cbt-session",
		"GET /v1/resource-definitions/res/snapshots/snap/cbt-session/volumes/0/extents",
		"GET /v1/resource-definitions/res/snapshots/snap/cbt-session/volumes/1/extents?max_extents=100&mode=zero&start_offset=1114112",
		"DELETE /v1/resource-definitions/res/snapshots/snap/cbt-session",
	}, requests)
	assert.Equal(t, `{"node":"node1"}`, startBody)

	// LINSTOR only picks the node if the field is missing, it rejects "".
	_, err = cl.Resources.StartCbtSession(t.Context(), "res", "snap", "")
	assert.NoError(t, err)
	assert.Equal(t, `{}`, startBody)
}

func TestCbtErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/resource-definitions/res/snapshots/gone/cbt-session":
			w.WriteHeader(http.StatusNotFound)
		case "/v1/resource-definitions/res/snapshots/first/cbt-session/volumes/0/extents":
			// The first CBT snapshot of a volume has no tracking interval.
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`[{"ret_code":-4611686018427386937,"message":"The snapshot holds no changes to base an incremental backup on","correction":"Make a full backup."}]`))
		}
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	cl, err := client.NewClient(client.HTTPClient(srv.Client()), client.BaseURL(u))
	require.NoError(t, err)

	_, err = cl.Resources.GetCbtSession(t.Context(), "res", "gone")
	assert.ErrorIs(t, err, client.NotFoundError)
	assert.ErrorIs(t, cl.Resources.FinishCbtSession(t.Context(), "res", "gone"), client.NotFoundError)

	_, err = cl.Resources.GetCbtExtents(t.Context(), "res", "first", 0)
	assert.True(t, client.IsApiCallError(err, linstor.FailCbtFullBackupRequired), "got %v", err)
}
