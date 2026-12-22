package certificate

import (
	"context"
	"uuid"
)

type certificateService struct{}

func (c *certificateService) SignCsr(ctx context.Context, csrDER []byte, deviceId uuid.UUID) ([]byte, error) {
	//TODO implement me
	panic("implement me")
}
