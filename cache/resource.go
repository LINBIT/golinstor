package cache

import (
	"context"
	"time"

	"github.com/LINBIT/golinstor/client"
	"github.com/LINBIT/golinstor/clonestatus"
)

// ResourceCache caches responses from a client.ResourceProvider.
type ResourceCache struct {
	// Timeout for the cached responses.
	Timeout time.Duration

	resourceCache cache
	snapshotCache cache
}

// backupShim hooks into the backup provider and invalidates the resource cache on certain operations.
type backupShim struct {
	client.BackupProvider
	resourceCache *cache
	snapshotCache *cache
}

// resourceDefinitionShim invalidates the resource cache on resource definition operations that change resources.
type resourceDefinitionShim struct {
	client.ResourceDefinitionProvider
	resourceCache *cache
}

// resourceGroupShim invalidates the resource cache on resource group operations that place resources.
type resourceGroupShim struct {
	client.ResourceGroupProvider
	resourceCache *cache
}

// nodeResourceShim invalidates the resource and snapshot caches on node operations that remove or move them.
type nodeResourceShim struct {
	client.NodeProvider
	resourceCache *cache
	snapshotCache *cache
}

func (r *ResourceCache) apply(c *client.Client) {
	c.Resources = &resourceCacheProvider{
		cl:    c.Resources,
		cache: r,
	}
	c.Backup = backupShim{
		BackupProvider: c.Backup,
		resourceCache:  &r.resourceCache,
		snapshotCache:  &r.snapshotCache,
	}
	c.ResourceDefinitions = resourceDefinitionShim{
		ResourceDefinitionProvider: c.ResourceDefinitions,
		resourceCache:              &r.resourceCache,
	}
	c.ResourceGroups = resourceGroupShim{
		ResourceGroupProvider: c.ResourceGroups,
		resourceCache:         &r.resourceCache,
	}
	c.Nodes = nodeResourceShim{
		NodeProvider:  c.Nodes,
		resourceCache: &r.resourceCache,
		snapshotCache: &r.snapshotCache,
	}
}

type resourceCacheProvider struct {
	cl    client.ResourceProvider
	cache *ResourceCache
}

var _ client.ResourceProvider = &resourceCacheProvider{}
var _ client.BackupProvider = backupShim{}
var _ client.ResourceDefinitionProvider = resourceDefinitionShim{}
var _ client.ResourceGroupProvider = resourceGroupShim{}
var _ client.NodeProvider = nodeResourceShim{}

func (r *resourceCacheProvider) GetResourceView(ctx context.Context, opts ...*client.ListOpts) ([]client.ResourceWithVolumes, error) {
	result, err := r.cache.resourceCache.Get(r.cache.Timeout, func() (any, error) {
		return r.cl.GetResourceView(ctx, cacheOpt)
	})
	if err != nil {
		return nil, err
	}

	return filterNodeAndPoolOpts(result.([]client.ResourceWithVolumes), opts...), nil
}

func (r *resourceCacheProvider) GetAll(ctx context.Context, resName string, opts ...*client.ListOpts) ([]client.Resource, error) {
	ress, err := r.GetResourceView(ctx, opts...)
	if err != nil {
		return nil, err
	}

	var result []client.Resource

	for i := range ress {
		if ress[i].Name == resName {
			result = append(result, ress[i].Resource)
		}
	}

	return result, nil
}

func (r *resourceCacheProvider) Get(ctx context.Context, resName, nodeName string, opts ...*client.ListOpts) (client.Resource, error) {
	ress, err := r.GetAll(ctx, resName, opts...)
	if err != nil {
		return client.Resource{}, err
	}

	for i := range ress {
		if ress[i].NodeName == nodeName {
			return ress[i], nil
		}
	}
	return client.Resource{}, client.NotFoundError
}

func (r *resourceCacheProvider) GetVolumes(ctx context.Context, resName, nodeName string, opts ...*client.ListOpts) ([]client.Volume, error) {
	ress, err := r.GetResourceView(ctx, opts...)
	if err != nil {
		return nil, err
	}

	var result []client.Volume
	for i := range ress {
		if ress[i].NodeName != nodeName || ress[i].Name != resName {
			continue
		}

		result = append(result, ress[i].Volumes...)
	}

	return result, nil
}

func (r *resourceCacheProvider) GetVolume(ctx context.Context, resName, nodeName string, volNr int, opts ...*client.ListOpts) (client.Volume, error) {
	volumes, err := r.GetVolumes(ctx, resName, nodeName, opts...)
	if err != nil {
		return client.Volume{}, err
	}

	for i := range volumes {
		if int(volumes[i].VolumeNumber) == volNr {
			return volumes[i], nil
		}
	}

	return client.Volume{}, client.NotFoundError
}

func (r *resourceCacheProvider) Create(ctx context.Context, res client.ResourceCreate) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Create(ctx, res)
}

func (r *resourceCacheProvider) Modify(ctx context.Context, resName, nodeName string, props client.GenericPropsModify) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Modify(ctx, resName, nodeName, props)
}

func (r *resourceCacheProvider) Delete(ctx context.Context, resName, nodeName string, opts ...*client.ResourceDeleteOpts) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Delete(ctx, resName, nodeName, opts...)
}

func (r *resourceCacheProvider) ModifyVolume(ctx context.Context, resName, nodeName string, volNr int, props client.GenericPropsModify) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.ModifyVolume(ctx, resName, nodeName, volNr, props)
}

func (r *resourceCacheProvider) Diskless(ctx context.Context, resName, nodeName, disklessPoolName string) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Diskless(ctx, resName, nodeName, disklessPoolName)
}

func (r *resourceCacheProvider) Diskful(ctx context.Context, resName, nodeName, storagePoolName string, props *client.ToggleDiskDiskfulProps) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Diskful(ctx, resName, nodeName, storagePoolName, props)
}

func (r *resourceCacheProvider) Migrate(ctx context.Context, resName, fromNodeName, toNodeName, storagePoolName string) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Migrate(ctx, resName, fromNodeName, toNodeName, storagePoolName)
}

func (r *resourceCacheProvider) Autoplace(ctx context.Context, resName string, apr client.AutoPlaceRequest) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Autoplace(ctx, resName, apr)
}

func (r *resourceCacheProvider) Activate(ctx context.Context, resName string, nodeName string) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Activate(ctx, resName, nodeName)
}

func (r *resourceCacheProvider) Deactivate(ctx context.Context, resName string, nodeName string) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.Deactivate(ctx, resName, nodeName)
}

func (r *resourceCacheProvider) MakeAvailable(ctx context.Context, resName, nodeName string, makeAvailable client.ResourceMakeAvailable) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.MakeAvailable(ctx, resName, nodeName, makeAvailable)
}

func (r *resourceCacheProvider) UnmakeAvailable(ctx context.Context, resName, nodeName string) error {
	defer r.cache.resourceCache.Invalidate()
	return r.cl.UnmakeAvailable(ctx, resName, nodeName)
}

func (r *resourceCacheProvider) GetSnapshotView(ctx context.Context, opts ...*client.ListOpts) ([]client.Snapshot, error) {
	result, err := r.cache.snapshotCache.Get(r.cache.Timeout, func() (any, error) {
		return r.cl.GetSnapshotView(ctx, cacheOpt)
	})
	if err != nil {
		return nil, err
	}

	return filterNodeAndPoolOpts(result.([]client.Snapshot), opts...), nil
}

func (r *resourceCacheProvider) GetSnapshots(ctx context.Context, resName string, opts ...*client.ListOpts) ([]client.Snapshot, error) {
	snaps, err := r.GetSnapshotView(ctx, opts...)
	if err != nil {
		return nil, err
	}

	var result []client.Snapshot
	for i := range snaps {
		if snaps[i].ResourceName == resName {
			result = append(result, snaps[i])
		}
	}

	return result, nil
}

func (r *resourceCacheProvider) GetSnapshot(ctx context.Context, resName, snapName string, opts ...*client.ListOpts) (client.Snapshot, error) {
	snaps, err := r.GetSnapshots(ctx, resName, opts...)
	if err != nil {
		return client.Snapshot{}, err
	}

	for i := range snaps {
		if snaps[i].Name == snapName {
			return snaps[i], nil
		}
	}

	return client.Snapshot{}, client.NotFoundError
}

func (r *resourceCacheProvider) CreateSnapshot(ctx context.Context, snapshot client.Snapshot) error {
	defer r.cache.snapshotCache.Invalidate()
	return r.cl.CreateSnapshot(ctx, snapshot)
}

func (r *resourceCacheProvider) CreateSnapshots(ctx context.Context, snapshots ...client.Snapshot) error {
	defer r.cache.snapshotCache.Invalidate()
	return r.cl.CreateSnapshots(ctx, snapshots...)
}

func (r *resourceCacheProvider) DeleteSnapshot(ctx context.Context, resName, snapName string, opts ...*client.SnapshotDeleteOpts) error {
	defer r.cache.snapshotCache.Invalidate()
	return r.cl.DeleteSnapshot(ctx, resName, snapName, opts...)
}

func (r *resourceCacheProvider) RestoreSnapshot(ctx context.Context, origResName, snapName string, snapRestoreConf client.SnapshotRestore) error {
	// This will create new resources, not touch snapshots
	defer r.cache.resourceCache.Invalidate()
	return r.cl.RestoreSnapshot(ctx, origResName, snapName, snapRestoreConf)
}

func (r *resourceCacheProvider) RestoreVolumeDefinitionSnapshot(ctx context.Context, origResName, snapName string, snapRestoreConf client.SnapshotRestore) error {
	// This will create new resources, not touch snapshots
	defer r.cache.resourceCache.Invalidate()
	return r.cl.RestoreVolumeDefinitionSnapshot(ctx, origResName, snapName, snapRestoreConf)
}

func (r *resourceCacheProvider) RollbackSnapshot(ctx context.Context, resName, snapName string) error {
	return r.cl.RollbackSnapshot(ctx, resName, snapName)
}

func (r *resourceCacheProvider) StartCbtSession(ctx context.Context, resName, snapName, nodeName string) (client.CbtSession, error) {
	// The session creates a temporary resource and sets a property on the
	// snapshot
	defer r.cache.resourceCache.Invalidate()
	defer r.cache.snapshotCache.Invalidate()
	return r.cl.StartCbtSession(ctx, resName, snapName, nodeName)
}

func (r *resourceCacheProvider) GetCbtSession(ctx context.Context, resName, snapName string) (client.CbtSession, error) {
	return r.cl.GetCbtSession(ctx, resName, snapName)
}

func (r *resourceCacheProvider) GetCbtExtents(ctx context.Context, resName, snapName string, volNr int, opts ...*client.CbtExtentsOpts) (client.CbtExtents, error) {
	return r.cl.GetCbtExtents(ctx, resName, snapName, volNr, opts...)
}

func (r *resourceCacheProvider) FinishCbtSession(ctx context.Context, resName, snapName string) error {
	// Finishing deletes the temporary resource and the snapshot's property
	defer r.cache.resourceCache.Invalidate()
	defer r.cache.snapshotCache.Invalidate()
	return r.cl.FinishCbtSession(ctx, resName, snapName)
}

func (r *resourceCacheProvider) GetConnections(ctx context.Context, resName, nodeAName, nodeBName string, opts ...*client.ListOpts) ([]client.ResourceConnection, error) {
	return r.cl.GetConnections(ctx, resName, nodeAName, nodeBName, opts...)
}

func (r *resourceCacheProvider) ModifyConnection(ctx context.Context, resName, nodeAName, nodeBName string, props client.GenericPropsModify) error {
	return r.cl.ModifyConnection(ctx, resName, nodeAName, nodeBName, props)
}

func (r *resourceCacheProvider) ModifyDRBDProxy(ctx context.Context, resName string, props client.DrbdProxyModify) error {
	return r.cl.ModifyDRBDProxy(ctx, resName, props)
}

func (r *resourceCacheProvider) EnableDRBDProxy(ctx context.Context, resName, nodeAName, nodeBName string) error {
	return r.cl.EnableDRBDProxy(ctx, resName, nodeAName, nodeBName)
}

func (r *resourceCacheProvider) DisableDRBDProxy(ctx context.Context, resName, nodeAName, nodeBName string) error {
	return r.cl.DisableDRBDProxy(ctx, resName, nodeAName, nodeBName)
}

func (r *resourceCacheProvider) QueryMaxVolumeSize(ctx context.Context, filter client.AutoSelectFilter) (client.MaxVolumeSizes, error) {
	return r.cl.QueryMaxVolumeSize(ctx, filter)
}

func (r *resourceCacheProvider) GetPropsInfos(ctx context.Context, resName string, opts ...*client.ListOpts) ([]client.PropsInfo, error) {
	return r.cl.GetPropsInfos(ctx, resName, opts...)
}

func (r *resourceCacheProvider) GetVolumeDefinitionPropsInfos(ctx context.Context, resName string, opts ...*client.ListOpts) ([]client.PropsInfo, error) {
	return r.cl.GetVolumeDefinitionPropsInfos(ctx, resName, opts...)
}

func (r *resourceCacheProvider) GetVolumePropsInfos(ctx context.Context, resName, nodeName string, opts ...*client.ListOpts) ([]client.PropsInfo, error) {
	return r.cl.GetVolumePropsInfos(ctx, resName, nodeName, opts...)
}

func (r *resourceCacheProvider) GetConnectionPropsInfos(ctx context.Context, resName string, opts ...*client.ListOpts) ([]client.PropsInfo, error) {
	return r.cl.GetConnectionPropsInfos(ctx, resName, opts...)
}

func (b backupShim) Restore(ctx context.Context, remoteName string, request client.BackupRestoreRequest) error {
	defer b.snapshotCache.Invalidate()
	defer b.resourceCache.Invalidate()
	return b.BackupProvider.Restore(ctx, remoteName, request)
}

func (b backupShim) Create(ctx context.Context, remoteName string, request client.BackupCreate) (string, error) {
	defer b.snapshotCache.Invalidate()
	return b.BackupProvider.Create(ctx, remoteName, request)
}

func (b backupShim) Ship(ctx context.Context, remoteName string, request client.BackupShipRequest) (string, error) {
	defer b.snapshotCache.Invalidate()
	return b.BackupProvider.Ship(ctx, remoteName, request)
}

func (d resourceDefinitionShim) Delete(ctx context.Context, resDefName string) error {
	defer d.resourceCache.Invalidate()
	return d.ResourceDefinitionProvider.Delete(ctx, resDefName)
}

func (d resourceDefinitionShim) Truncate(ctx context.Context, resDefName string, opts ...*client.ResourceDefinitionTruncateOpts) error {
	defer d.resourceCache.Invalidate()
	return d.ResourceDefinitionProvider.Truncate(ctx, resDefName, opts...)
}

func (d resourceDefinitionShim) CreateVolumeDefinition(ctx context.Context, resDefName string, volDef client.VolumeDefinitionCreate) error {
	defer d.resourceCache.Invalidate()
	return d.ResourceDefinitionProvider.CreateVolumeDefinition(ctx, resDefName, volDef)
}

func (d resourceDefinitionShim) ModifyVolumeDefinition(ctx context.Context, resDefName string, volNr int, props client.VolumeDefinitionModify) error {
	defer d.resourceCache.Invalidate()
	return d.ResourceDefinitionProvider.ModifyVolumeDefinition(ctx, resDefName, volNr, props)
}

func (d resourceDefinitionShim) DeleteVolumeDefinition(ctx context.Context, resDefName string, volNr int) error {
	defer d.resourceCache.Invalidate()
	return d.ResourceDefinitionProvider.DeleteVolumeDefinition(ctx, resDefName, volNr)
}

func (d resourceDefinitionShim) Clone(ctx context.Context, srcResDef string, request client.ResourceDefinitionCloneRequest) (client.ResourceDefinitionCloneStarted, error) {
	defer d.resourceCache.Invalidate()
	return d.ResourceDefinitionProvider.Clone(ctx, srcResDef, request)
}

// CloneStatus invalidates the resource cache once the clone has finished: the cloned resources are created
// asynchronously, so any response cached while the clone was running may be missing them.
func (d resourceDefinitionShim) CloneStatus(ctx context.Context, srcResDef, targetResDef string) (client.ResourceDefinitionCloneStatus, error) {
	status, err := d.ResourceDefinitionProvider.CloneStatus(ctx, srcResDef, targetResDef)
	if err == nil && status.Status != clonestatus.Cloning {
		d.resourceCache.Invalidate()
	}

	return status, err
}

func (g resourceGroupShim) Spawn(ctx context.Context, resGrpName string, resGrpSpwn client.ResourceGroupSpawn) error {
	defer g.resourceCache.Invalidate()
	return g.ResourceGroupProvider.Spawn(ctx, resGrpName, resGrpSpwn)
}

func (g resourceGroupShim) Adjust(ctx context.Context, resGrpName string, adjust client.ResourceGroupAdjust) error {
	defer g.resourceCache.Invalidate()
	return g.ResourceGroupProvider.Adjust(ctx, resGrpName, adjust)
}

func (g resourceGroupShim) AdjustAll(ctx context.Context, adjust client.ResourceGroupAdjust) error {
	defer g.resourceCache.Invalidate()
	return g.ResourceGroupProvider.AdjustAll(ctx, adjust)
}

func (n nodeResourceShim) Delete(ctx context.Context, nodeName string) error {
	defer n.snapshotCache.Invalidate()
	defer n.resourceCache.Invalidate()
	return n.NodeProvider.Delete(ctx, nodeName)
}

func (n nodeResourceShim) Lost(ctx context.Context, nodeName string) error {
	defer n.snapshotCache.Invalidate()
	defer n.resourceCache.Invalidate()
	return n.NodeProvider.Lost(ctx, nodeName)
}

func (n nodeResourceShim) Evict(ctx context.Context, nodeName string) error {
	defer n.resourceCache.Invalidate()
	return n.NodeProvider.Evict(ctx, nodeName)
}

func (n nodeResourceShim) Restore(ctx context.Context, nodeName string, restore client.NodeRestore) error {
	defer n.resourceCache.Invalidate()
	return n.NodeProvider.Restore(ctx, nodeName, restore)
}

func (n nodeResourceShim) Evacuate(ctx context.Context, nodeName string, evacuate client.NodeEvacuate) error {
	defer n.resourceCache.Invalidate()
	return n.NodeProvider.Evacuate(ctx, nodeName, evacuate)
}
