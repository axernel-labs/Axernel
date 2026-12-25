package modal

import (
	"context"
	"fmt"

	"github.com/axernel-labs/axernel/pkg/compute"
	sdk "github.com/modal-labs/modal-client/go"
)

var _ compute.SnapshotProvider = (*Provider)(nil)

func (p *Provider) CreateSnapshot(
	ctx context.Context,
	reference compute.InstanceReference,
) (*compute.Snapshot, error) {
	sandbox, err := p.sandboxByID(ctx, reference)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = sandbox.Detach()
	}()

	image, err := sandbox.SnapshotFilesystem(ctx, &sdk.SandboxSnapshotFilesystemParams{
		TTL: sdk.NoExpiryTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("create filesystem snapshot for Modal sandbox %s: %w", reference.ProviderResourceID, err)
	}

	return &compute.Snapshot{
		Modal: &compute.ModalSnapshot{SnapshotID: image.ImageID},
	}, nil
}

func (p *Provider) DeleteSnapshot(ctx context.Context, snapshot *compute.Snapshot) error {
	if snapshot == nil || snapshot.Modal == nil || snapshot.Modal.SnapshotID == "" {
		return fmt.Errorf("invalid Modal snapshot")
	}

	snapshotID := snapshot.Modal.SnapshotID
	err := p.client.Images.Delete(ctx, snapshotID, nil)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete Modal snapshot %s: %w", snapshotID, err)
	}
	return nil
}
