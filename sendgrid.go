package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	sendGridMailEndpoint  = "https://api.sendgrid.com/v3/mail/send"
	sendGridBatchSize     = 1000
	maxEmailSubjectLength = 180
	maxEmailBodyLength    = 20000
	unsubscribeURLTag     = "{{nexgen_unsubscribe_url}}"
)

var sendGridHTTPClient = &http.Client{
	Timeout: 20 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type sendGridConfig struct {
	APIKey             string
	FromEmail          string
	FromName           string
	UnsubscribeGroupID int
}

type sendGridAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type sendGridPersonalization struct {
	To []sendGridAddress `json:"to"`
}

type sendGridContent struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type sendGridASM struct {
	GroupID         int   `json:"group_id"`
	GroupsToDisplay []int `json:"groups_to_display,omitempty"`
}

type sendGridSubscriptionTracking struct {
	Enable          bool   `json:"enable"`
	SubstitutionTag string `json:"substitution_tag,omitempty"`
}

type sendGridTrackingSettings struct {
	SubscriptionTracking sendGridSubscriptionTracking `json:"subscription_tracking"`
}

type sendGridPayload struct {
	Personalizations []sendGridPersonalization `json:"personalizations"`
	From             sendGridAddress           `json:"from"`
	Subject          string                    `json:"subject"`
	Content          []sendGridContent         `json:"content"`
	ASM              *sendGridASM              `json:"asm,omitempty"`
	TrackingSettings *sendGridTrackingSettings `json:"tracking_settings,omitempty"`
}

func sendGridConfigFromEnv(newsletter bool) (sendGridConfig, error) {
	config := sendGridConfig{
		APIKey:    strings.TrimSpace(os.Getenv("SENDGRID_API_KEY")),
		FromEmail: strings.TrimSpace(os.Getenv("SENDGRID_FROM_EMAIL")),
		FromName:  strings.TrimSpace(os.Getenv("SENDGRID_FROM_NAME")),
	}
	if config.APIKey == "" || config.FromEmail == "" {
		return sendGridConfig{}, errors.New("SendGrid is not configured; set SENDGRID_API_KEY and SENDGRID_FROM_EMAIL")
	}

	from, err := mail.ParseAddress(config.FromEmail)
	if err != nil {
		return sendGridConfig{}, errors.New("SENDGRID_FROM_EMAIL must be a valid verified sender address")
	}
	config.FromEmail = from.Address
	if config.FromName == "" {
		config.FromName = "NexGen Guru Consulting"
	}
	if len(config.FromName) > 100 || strings.ContainsAny(config.FromName, "\r\n") {
		return sendGridConfig{}, errors.New("SENDGRID_FROM_NAME is invalid")
	}

	if newsletter {
		groupID, err := strconv.Atoi(strings.TrimSpace(os.Getenv("SENDGRID_UNSUBSCRIBE_GROUP_ID")))
		if err != nil || groupID < 1 {
			return sendGridConfig{}, errors.New("set SENDGRID_UNSUBSCRIBE_GROUP_ID to a valid SendGrid unsubscribe group")
		}
		config.UnsubscribeGroupID = groupID
	}
	return config, nil
}

func sendGridConfigured(newsletter bool) bool {
	_, err := sendGridConfigFromEnv(newsletter)
	return err == nil
}

func sendGridSend(
	ctx context.Context,
	client *http.Client,
	endpoint string,
	config sendGridConfig,
	recipients []string,
	subject string,
	body string,
	newsletter bool,
) (int, error) {
	subject = strings.TrimSpace(subject)
	body = strings.TrimSpace(body)
	if len(recipients) == 0 {
		return 0, errors.New("there are no recipients")
	}
	if subject == "" || utf8.RuneCountInString(subject) > maxEmailSubjectLength || strings.ContainsAny(subject, "\r\n") {
		return 0, errors.New("subject must be a single line of up to 180 characters")
	}
	if body == "" || len(body) > maxEmailBodyLength {
		return 0, errors.New("email body must be between 1 and 20000 bytes")
	}
	if config.APIKey == "" || config.FromEmail == "" {
		return 0, errors.New("SendGrid is not configured")
	}
	if newsletter && config.UnsubscribeGroupID < 1 {
		return 0, errors.New("a SendGrid unsubscribe group is required for newsletters")
	}
	if client == nil || endpoint == "" {
		return 0, errors.New("SendGrid client is not available")
	}

	for _, recipient := range recipients {
		address, err := mail.ParseAddress(strings.TrimSpace(recipient))
		if err != nil || address.Address != strings.TrimSpace(recipient) {
			return 0, errors.New("a recipient email address is invalid")
		}
	}

	payload := sendGridPayload{
		From:    sendGridAddress{Email: config.FromEmail, Name: config.FromName},
		Subject: subject,
		Content: []sendGridContent{{Type: "text/plain", Value: body}},
	}
	if newsletter {
		body += "\n\nUnsubscribe from these emails: " + unsubscribeURLTag
		if len(body) > maxEmailBodyLength {
			return 0, errors.New("email body is too long after adding the unsubscribe link")
		}
		payload.ASM = &sendGridASM{
			GroupID:         config.UnsubscribeGroupID,
			GroupsToDisplay: []int{config.UnsubscribeGroupID},
		}
		payload.TrackingSettings = &sendGridTrackingSettings{
			SubscriptionTracking: sendGridSubscriptionTracking{
				Enable:          true,
				SubstitutionTag: unsubscribeURLTag,
			},
		}
		payload.Content[0].Value = body
	}

	accepted := 0
	for start := 0; start < len(recipients); start += sendGridBatchSize {
		end := min(start+sendGridBatchSize, len(recipients))
		payload.Personalizations = make([]sendGridPersonalization, 0, end-start)
		for _, recipient := range recipients[start:end] {
			payload.Personalizations = append(payload.Personalizations, sendGridPersonalization{
				To: []sendGridAddress{{Email: strings.TrimSpace(recipient)}},
			})
		}

		encoded, err := json.Marshal(payload)
		if err != nil {
			return accepted, fmt.Errorf("encode SendGrid request: %w", err)
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
		if err != nil {
			return accepted, fmt.Errorf("create SendGrid request: %w", err)
		}
		request.Header.Set("Authorization", "Bearer "+config.APIKey)
		request.Header.Set("Content-Type", "application/json")

		response, err := client.Do(request)
		if err != nil {
			return accepted, fmt.Errorf("SendGrid request failed: %w", err)
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		_ = response.Body.Close()
		if response.StatusCode != http.StatusAccepted {
			return accepted, fmt.Errorf("SendGrid returned HTTP %d", response.StatusCode)
		}
		accepted += end - start
	}
	return accepted, nil
}
