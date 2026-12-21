package protected_resources

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	clientCreateForPR "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create_for_pr"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	prCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/create"
	scopeProvision "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/create_scopes_for_pr_client"
	assertionKeyCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys/application/create"
	secretCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_secrets/application/create"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type CreateProtectedResourceHandler struct {
	commandExecutor command.CommandExecutor
	prId            func(context.Context) (ids2.ProtectedResourceId, bool)
	subscriptionId  func(context.Context) (ids2.SubscriptionId, bool)
}

func NewCreateProtectedResourceHandler(
	commandExecutor command.CommandExecutor,
	prId func(context.Context) (ids2.ProtectedResourceId, bool),
	subscriptionId func(context.Context) (ids2.SubscriptionId, bool),
) *CreateProtectedResourceHandler {
	return &CreateProtectedResourceHandler{
		commandExecutor: commandExecutor,
		prId:            prId,
		subscriptionId:  subscriptionId,
	}
}

type createProtectedResourceRequest struct {
	Client *createManagementClientRequest `json:"client"`
	URL    string                         `json:"url"`
	Name   string                         `json:"name" binding:"required"`
}

type createManagementClientRequest struct {
	ID           string                         `json:"client_id"`
	AssertionKey *managementAssertionKeyRequest `json:"client_assertion_key"`
	Secret       *string                        `json:"client_secret" binding:"required_with=SecretID"`
	SecretID     string                         `json:"client_secret_id" binding:"required_with=Secret"`
}

type managementAssertionKeyRequest struct {
	ID        string `json:"client_assertion_key_id" binding:"required"`
	PublicKey string `json:"public_key" binding:"required"`
}

type createProtectedResourceResponse struct {
	ClientID             string `json:"client_id"`
	ClientAssertionKeyID string `json:"client_assertion_key_id,omitempty"`
	ClientSecretID       string `json:"client_secret_id,omitempty"`
}

func (h *CreateProtectedResourceHandler) Execute(c *gin.Context) (any, error) {
	prId, ok := h.prId(c.Request.Context())
	if !ok {
		return nil, app_errors.InternalError("MISSING_PROTECTED_RESOURCE_ID")
	}

	subscriptionId, ok := h.subscriptionId(c.Request.Context())
	if !ok {
		return nil, app_errors.InternalError("MISSING_SUBSCRIPTION_ID")
	}

	var req createProtectedResourceRequest
	if err := c.ShouldBindWith(&req, binding.JSON); err != nil {
		return nil, app_errors.InvalidRequestBodyError(err)
	}

	prOwnership := protected_resources.NewOwnership(subscriptionId)
	var clientId ids2.ClientId
	if req.Client == nil || req.Client.ID == "" {
		clientId = ids2.NewClientId()
	} else {
		var err error
		clientId, err = ids2.NewClientIdFromString(req.Client.ID)
		if err != nil {
			return nil, app_errors.BadRequestError("INVALID_CLIENT_ID")
		}
	}
	response := createProtectedResourceResponse{ClientID: clientId.String()}
	commands := []command.Command{
		prCreate.NewCommand(prId, req.Name, prOwnership, false).WithURL(req.URL),
		clientCreateForPR.NewCommand(clientId, prId, "manager-"+prId.String()),
		scopeProvision.NewCommand(clientId),
	}
	if req.Client != nil && req.Client.AssertionKey != nil {
		keyId, err := ids2.NewClientAssertionKeyIdFromString(req.Client.AssertionKey.ID)
		if err != nil {
			return nil, app_errors.BadRequestError("INVALID_CLIENT_ASSERTION_KEY_ID")
		}
		commands = append(commands, assertionKeyCreate.NewDefaultCommand(keyId, clientId, req.Client.AssertionKey.PublicKey))
		response.ClientAssertionKeyID = keyId.String()
	}
	if req.Client != nil && req.Client.Secret != nil {
		secretId, err := ids2.NewClientSecretIdFromString(req.Client.SecretID)
		if err != nil {
			return nil, app_errors.BadRequestError("INVALID_CLIENT_SECRET_ID")
		}
		commands = append(commands, secretCreate.NewCommand(secretId, clientId, *req.Client.Secret))
		response.ClientSecretID = secretId.String()
	}
	if err := h.commandExecutor.MultipleExecution(c.Request.Context(), commands...); err != nil {
		return nil, err
	}
	return response, nil
}

func (h *CreateProtectedResourceHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusCreated, result)
	return nil
}

func (h *CreateProtectedResourceHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
