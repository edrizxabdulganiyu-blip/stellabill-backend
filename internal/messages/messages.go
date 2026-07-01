package messages

import "fmt"

type MessageID string

const (
	DefaultLocale = "en"

	// Authentication and authorization
	MsgMissingAuthorizationHeader MessageID = "missing_authorization_header"
	MsgInvalidAuthorizationFormat MessageID = "invalid_authorization_format"
	MsgInvalidOrExpiredToken      MessageID = "invalid_or_expired_token"
	MsgInvalidIssuer              MessageID = "invalid_issuer"
	MsgInvalidAudience            MessageID = "invalid_audience"
	MsgMissingRole                MessageID = "missing_role"
	MsgInsufficientPermissions    MessageID = "insufficient_permissions"
	MsgUnauthorized               MessageID = "unauthorized"
	MsgForbidden                  MessageID = "forbidden"

	// Request validation
	MsgInvalidJSONPayload                       MessageID = "invalid_json_payload"
	MsgInvalidRequestBody                       MessageID = "invalid_request_body"
	MsgMissingRequestBody                       MessageID = "missing_request_body"
	MsgRequestBodyDoesNotConformToOpenAPISchema MessageID = "request_body_does_not_conform_to_openapi_schema"
	MsgValidationFailed                         MessageID = "validation_failed"
	MsgInvalidCursorFormat                      MessageID = "invalid_cursor_format"
	MsgInvalidKeyID                             MessageID = "invalid_key_id"
	MsgInvalidStatus                            MessageID = "invalid_status"
	MsgMissingTenantContext                     MessageID = "missing_tenant_context"
	MsgMissingAuthenticationCredentials         MessageID = "missing_authentication_credentials"
	MsgInsufficientPermissionsToViewReports     MessageID = "insufficient_permissions_to_view_reports"
	MsgCannotReconcileOtherTenantSubscriptions  MessageID = "cannot_reconcile_other_tenant_subscriptions"
	MsgCustomerIDIsRequired                     MessageID = "customer_id_is_required"
	MsgIDIsRequired                             MessageID = "id_is_required"
	MsgStatementNotFound                        MessageID = "statement_not_found"
	MsgStartAfterMustBeValidRFC3339             MessageID = "start_after_must_be_valid_rfc3339"
	MsgEndBeforeMustBeValidRFC3339              MessageID = "end_before_must_be_valid_rfc3339"
	MsgLimitMustBePositiveInteger               MessageID = "limit_must_be_positive_integer"
	MsgServiceUnavailable                       MessageID = "service_unavailable"
	MsgExportJobNotFound                        MessageID = "export_job_not_found"
	MsgExportAlreadyInProgress                  MessageID = "export_already_in_progress"
	MsgPermissionDeniedExportTenantData         MessageID = "permission_denied_export_tenant_data"
	MsgCannotReconcileSubscriptions             MessageID = "cannot_reconcile_subscriptions"
	MsgInvalidWebhookID                         MessageID = "invalid_webhook_id"
	MsgInvalidTenantContext                     MessageID = "invalid_tenant_context"
	MsgSubscriberKeyRepositoryNotAvailable      MessageID = "subscriber_key_repository_not_available"
	MsgSubscriberKeyNotFound                    MessageID = "subscriber_key_not_found"
	MsgFeatureFlagNotFound                      MessageID = "feature_flag_not_found"
	MsgSwapFailed                               MessageID = "swap_failed"
	MsgFailedRetrieveSubscriptions              MessageID = "failed_retrieve_subscriptions"
	MsgInvalidPayload                           MessageID = "invalid_payload"
	MsgUnknownEventType                         MessageID = "unknown_event_type"
	MsgMissingSubscriptionID                    MessageID = "missing_subscription_id"
	MsgMissingStatementID                       MessageID = "missing_statement_id"
	MsgIdempotencyKeyHeaderRequired             MessageID = "idempotency_key_header_required"
	MsgIdempotencyKeyTooLong                    MessageID = "idempotency_key_too_long"
	MsgFailedReadRequestBody                    MessageID = "failed_read_request_body"
	MsgIdempotencyKeyReused                     MessageID = "idempotency_key_reused"
	MsgIdempotencyCheckFailed                   MessageID = "idempotency_check_failed"
	MsgConcurrentRequestInProgress              MessageID = "concurrent_request_in_progress"
	MsgUnsupportedEncoding                      MessageID = "unsupported_encoding"
	MsgFeatureUnavailable                       MessageID = "feature_unavailable"
	MsgRequiredFeatureUnavailable               MessageID = "required_feature_unavailable"
	MsgDecompressionBomb                        MessageID = "decompression_bomb"
	MsgResourceNotFound                         MessageID = "resource_not_found"
	MsgResourceNotFoundWithName                 MessageID = "resource_not_found_with_name"
	MsgResourceDeleted                          MessageID = "resource_deleted"
	MsgUnexpectedError                          MessageID = "unexpected_error"
	MsgRateLimitExceeded                        MessageID = "rate_limit_exceeded"
	MsgBadRequest                               MessageID = "bad_request"
	MsgRequestTooLarge                          MessageID = "request_too_large"

	// Date and time validation
	MsgInvalidFromDate   MessageID = "invalid_from_date"
	MsgInvalidToDate     MessageID = "invalid_to_date"
	MsgToMustBeAfterFrom MessageID = "to_must_be_after_from"
	MsgInvalidTenantID   MessageID = "tenant_id_is_required"

	// Service failures
	MsgFailedRetrieveFeeHistory           MessageID = "failed_retrieve_fee_history"
	MsgFailedFetchReconciliationSnapshots MessageID = "failed_fetch_reconciliation_snapshots"
	MsgFailedLoadReports                  MessageID = "failed_load_reports"
	MsgFailedListStatements               MessageID = "failed_list_statements"
	MsgFailedFetchStatement               MessageID = "failed_fetch_statement"
	MsgFailedRetrievePlans                MessageID = "failed_retrieve_plans"
	MsgFailedLoadPlans                    MessageID = "failed_load_plans"
	MsgFailedRegisterSubscriberKey        MessageID = "failed_register_subscriber_key"
	MsgFailedListSubscriberKeys           MessageID = "failed_list_subscriber_keys"
	MsgFailedRetrieveAttempts             MessageID = "failed_retrieve_attempts"
	MsgFailedCreateOutboxEvent            MessageID = "failed_create_outbox_event"
	MsgFailedStoreOutboxEvent             MessageID = "failed_store_outbox_event"
	MsgFailedCreateExportJob              MessageID = "failed_create_export_job"
	MsgFailedListSubscriberKeysAgain      MessageID = "failed_list_subscriber_keys_again"
)

var catalog = map[string]map[MessageID]string{
	DefaultLocale: {
		MsgMissingAuthorizationHeader:               "Missing authorization header",
		MsgInvalidAuthorizationFormat:               "Invalid authorization format",
		MsgInvalidOrExpiredToken:                    "Invalid or expired token",
		MsgInvalidIssuer:                            "Invalid issuer",
		MsgInvalidAudience:                          "Invalid audience",
		MsgMissingRole:                              "Missing role - ensure JWT middleware is applied",
		MsgInsufficientPermissions:                  "Insufficient permissions for this operation",
		MsgUnauthorized:                             "Unauthorized",
		MsgForbidden:                                "Forbidden",
		MsgInvalidJSONPayload:                       "Invalid JSON payload",
		MsgInvalidRequestBody:                       "Invalid request body",
		MsgMissingRequestBody:                       "Missing request body",
		MsgRequestBodyDoesNotConformToOpenAPISchema: "Request body does not conform to OpenAPI schema",
		MsgValidationFailed:                         "Validation failed",
		MsgInvalidCursorFormat:                      "Invalid cursor format",
		MsgInvalidKeyID:                             "Invalid key ID",
		MsgInvalidStatus:                            "Invalid status",
		MsgMissingTenantContext:                     "Missing tenant context",
		MsgMissingAuthenticationCredentials:         "Missing authentication credentials",
		MsgInsufficientPermissionsToViewReports:     "Insufficient permissions to view reports",
		MsgCannotReconcileOtherTenantSubscriptions:  "Cannot reconcile subscriptions belonging to another tenant",
		MsgCustomerIDIsRequired:                     "customer_id is required",
		MsgIDIsRequired:                             "id is required",
		MsgStatementNotFound:                        "Statement not found",
		MsgInvalidTenantContext:                     "Missing tenant context",
		MsgSubscriberKeyRepositoryNotAvailable:      "Subscriber key repository not available",
		MsgSubscriberKeyNotFound:                    "Subscriber key not found",
		MsgFeatureFlagNotFound:                      "Feature flag not found",
		MsgSwapFailed:                               "Swap failed",
		MsgFailedRetrieveSubscriptions:              "Failed to retrieve subscriptions",
		MsgInvalidPayload:                           "Invalid payload",
		MsgUnknownEventType:                         "Unrecognised event_type",
		MsgMissingSubscriptionID:                    "data.subscription_id is required",
		MsgMissingStatementID:                       "data.statement_id is required",
		MsgRateLimitExceeded:                        "Too many requests. Please try again later.",
		MsgBadRequest:                               "Bad request",
		MsgRequestTooLarge:                          "Request entity too large",
		MsgStartAfterMustBeValidRFC3339:             "start_after must be a valid RFC3339 timestamp",
		MsgEndBeforeMustBeValidRFC3339:              "end_before must be a valid RFC3339 timestamp",
		MsgLimitMustBePositiveInteger:               "limit must be a positive integer",
		MsgServiceUnavailable:                       "Service unavailable",
		MsgExportJobNotFound:                        "Export job not found",
		MsgExportAlreadyInProgress:                  "An export is already in progress for this tenant",
		MsgPermissionDeniedExportTenantData:         "You do not have permission to export this tenant's data",
		MsgCannotReconcileSubscriptions:             "Cannot reconcile subscriptions belonging to another tenant",
		MsgInvalidWebhookID:                         "Invalid webhook id",
		MsgInvalidFromDate:                          "Invalid 'from' date, use RFC3339",
		MsgInvalidToDate:                            "Invalid 'to' date, use RFC3339",
		MsgToMustBeAfterFrom:                        "'to' must be after 'from'",
		MsgInvalidTenantID:                          "tenant_id is required",
		MsgFailedRetrieveFeeHistory:                 "Failed to retrieve fee history",
		MsgFailedFetchReconciliationSnapshots:       "Failed to fetch reconciliation snapshots",
		MsgFailedLoadReports:                        "Failed to load reports",
		MsgFailedListStatements:                     "Failed to list statements",
		MsgFailedFetchStatement:                     "Failed to fetch statement",
		MsgFailedRetrievePlans:                      "Failed to retrieve plans",
		MsgFailedLoadPlans:                          "Failed to load plans",
		MsgFailedRegisterSubscriberKey:              "Failed to register subscriber key",
		MsgFailedListSubscriberKeys:                 "Failed to list subscriber keys",
		MsgFailedRetrieveAttempts:                   "Failed to retrieve attempts",
		MsgFailedCreateOutboxEvent:                  "Failed to create outbox event",
		MsgFailedStoreOutboxEvent:                   "Failed to store outbox event",
		MsgFailedCreateExportJob:                    "Failed to create export job",
		MsgIdempotencyKeyHeaderRequired:             "Idempotency-Key header is required",
		MsgIdempotencyKeyTooLong:                    "Idempotency-Key is too long",
		MsgFailedReadRequestBody:                    "Failed to read request body",
		MsgIdempotencyKeyReused:                     "Idempotency-Key reused with a different request",
		MsgIdempotencyCheckFailed:                   "Idempotency check failed",
		MsgConcurrentRequestInProgress:              "Concurrent request in progress",
		MsgUnsupportedEncoding:                      "Unsupported encoding",
		MsgFeatureUnavailable:                       "This feature is currently unavailable",
		MsgRequiredFeatureUnavailable:               "Required feature is currently unavailable",
		MsgDecompressionBomb:                        "Decompression bomb detected",
		MsgResourceNotFound:                         "The requested resource was not found",
		MsgResourceNotFoundWithName:                 "%s not found",
		MsgResourceDeleted:                          "The requested resource has been deleted",
		MsgUnexpectedError:                          "An unexpected error occurred",
	},
}

func Text(id MessageID, args ...interface{}) string {
	return TextLocale(DefaultLocale, id, args...)
}

func TextLocale(locale string, id MessageID, args ...interface{}) string {
	if locale == "" {
		locale = DefaultLocale
	}

	if entries, ok := catalog[locale]; ok {
		if value, ok := entries[id]; ok {
			if len(args) == 0 {
				return value
			}
			return fmt.Sprintf(value, args...)
		}
	}

	if len(args) == 0 {
		return string(id)
	}
	return fmt.Sprintf(string(id), args...)
}
