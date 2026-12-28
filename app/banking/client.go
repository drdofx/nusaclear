package banking

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"banking-architecture/models"
	"go.laravel.com/httpclient"
)

// PeerClient wraps Laravel Go's httpclient so outgoing bank-to-rail and
// rail-to-bank calls inherit timeouts and OpenTelemetry trace propagation.
type PeerClient struct {
	http    *httpclient.Client
	railURL string
	bimaURL string
	token   string
}

func NewPeerClient(base *httpclient.Client, railURL, bimaURL, token string) *PeerClient {
	if base == nil {
		base = httpclient.New(httpclient.Options{})
	}
	return &PeerClient{
		http:    base.AcceptJSON().Timeout(3 * time.Second),
		railURL: strings.TrimRight(railURL, "/"),
		bimaURL: strings.TrimRight(bimaURL, "/"),
		token:   token,
	}
}

func (c *PeerClient) authed() *httpclient.Client {
	client := c.http
	if c.token != "" {
		client = client.Token(c.token)
	}
	return client
}

func (c *PeerClient) LookupSettlement(ctx context.Context, id string) (models.Receipt, bool, error) {
	if c.railURL == "" {
		return models.Receipt{}, false, fmt.Errorf("RAIL_URL is required")
	}
	resp, err := c.authed().Get(ctx, c.railURL+"/settlements/"+id)
	if err != nil {
		return models.Receipt{}, false, err
	}
	if resp.Status == http.StatusNotFound {
		return models.Receipt{}, false, nil
	}
	if resp.Status != http.StatusOK {
		return models.Receipt{}, false, fmt.Errorf("rail lookup returned HTTP %d", resp.Status)
	}
	var receipt models.Receipt
	if err := json.Unmarshal(resp.Body, &receipt); err != nil {
		return models.Receipt{}, false, err
	}
	return receipt, true, nil
}

func (c *PeerClient) SubmitSettlement(ctx context.Context, input models.Instruction) (models.Receipt, error) {
	if c.railURL == "" {
		return models.Receipt{}, fmt.Errorf("RAIL_URL is required")
	}
	resp, err := c.authed().JSON(input).Post(ctx, c.railURL+"/settlements")
	if err != nil {
		return models.Receipt{}, err
	}
	if resp.Status != http.StatusOK {
		return models.Receipt{}, fmt.Errorf("rail submit returned HTTP %d", resp.Status)
	}
	var receipt models.Receipt
	if err := json.Unmarshal(resp.Body, &receipt); err != nil {
		return models.Receipt{}, err
	}
	return receipt, nil
}

func (c *PeerClient) DeliveryAttempts(ctx context.Context, id string) (int, error) {
	if c.railURL == "" {
		return 0, fmt.Errorf("RAIL_URL is required")
	}
	resp, err := c.authed().Get(ctx, c.railURL+"/settlements/"+id+"/delivery")
	if err != nil {
		return 0, err
	}
	if resp.Status != http.StatusOK {
		return 0, fmt.Errorf("rail delivery lookup returned HTTP %d", resp.Status)
	}
	var payload struct {
		Attempts int `json:"attempts"`
	}
	if err := json.Unmarshal(resp.Body, &payload); err != nil {
		return 0, err
	}
	return payload.Attempts, nil
}

func (c *PeerClient) SettlementReport(ctx context.Context) (models.RailSettlementReport, error) {
	if c.railURL == "" {
		return models.RailSettlementReport{}, fmt.Errorf("RAIL_URL is required")
	}
	resp, err := c.authed().Get(ctx, c.railURL+"/reports/settlements")
	if err != nil {
		return models.RailSettlementReport{}, err
	}
	if resp.Status != http.StatusOK {
		return models.RailSettlementReport{}, fmt.Errorf("rail report returned HTTP %d", resp.Status)
	}
	var report models.RailSettlementReport
	if err := json.Unmarshal(resp.Body, &report); err != nil {
		return models.RailSettlementReport{}, err
	}
	return report, nil
}

func (c *PeerClient) DeliverCredit(ctx context.Context, receipt models.Receipt) error {
	if c.bimaURL == "" {
		return fmt.Errorf("BIMA_URL is required")
	}
	resp, err := c.authed().JSON(receipt).Post(ctx, c.bimaURL+"/credits")
	if err != nil {
		return err
	}
	if resp.Status != http.StatusNoContent {
		return fmt.Errorf("bima credit returned HTTP %d", resp.Status)
	}
	return nil
}

func (c *PeerClient) LookupCredit(ctx context.Context, id string) (models.Receipt, bool, error) {
	if c.bimaURL == "" {
		return models.Receipt{}, false, fmt.Errorf("BIMA_URL is required")
	}
	resp, err := c.authed().Get(ctx, c.bimaURL+"/credits/"+id)
	if err != nil {
		return models.Receipt{}, false, err
	}
	if resp.Status == http.StatusNotFound {
		return models.Receipt{}, false, nil
	}
	if resp.Status != http.StatusOK {
		return models.Receipt{}, false, fmt.Errorf("bima lookup returned HTTP %d", resp.Status)
	}
	var receipt models.Receipt
	if err := json.Unmarshal(resp.Body, &receipt); err != nil {
		return models.Receipt{}, false, err
	}
	return receipt, true, nil
}
