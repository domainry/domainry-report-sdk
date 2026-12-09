package reportmodel

import querymodel "github.com/domainry/domainry-query-sdk/model"

type LocalizedTextMap map[string]map[string]string

// ReportDefinitionSchema is one immutable Report definition version. Related
// examples and policies are versioned with the Report instead of occupying
// independent generic-definition tables.
type ReportDefinitionSchema struct {
	Report                 ReportSchema                        `json:"report"`
	OperationStateExamples []ReportOperationStateExampleSchema `json:"operation_state_examples,omitempty"`
	SensitiveFieldPolicies []ReportSensitiveFieldPolicySchema  `json:"sensitive_field_policies,omitempty"`
	ExportControls         []ReportExportControlSchema         `json:"export_controls,omitempty"`
}

type ReportSchema struct {
	Key                  string                       `json:"key"`
	Name                 string                       `json:"name,omitempty"`
	I18n                 LocalizedTextMap             `json:"i18n,omitempty"`
	ObjectSQLV1          *querymodel.Schema           `json:"object_sql_v1"`
	RequiredPermissions  []string                     `json:"required_permissions,omitempty"`
	AudienceRoles        []string                     `json:"audience_roles,omitempty"`
	ExecutionScope       *ReportExecutionScopeSchema  `json:"execution_scope,omitempty"`
	EvidenceRequirements []ReportEvidenceRequirement  `json:"evidence_requirements,omitempty"`
	Materialization      *ReportMaterializationPolicy `json:"materialization,omitempty"`
}

type ReportExecutionScopeSchema struct {
	Mode string `json:"mode"`
}

const ReportExecutionScopeCrossTenantAggregateV1 = "cross_tenant_aggregate_v1"

func ReportCrossTenantAggregate(report ReportSchema) bool {
	return report.ExecutionScope != nil && report.ExecutionScope.Mode == ReportExecutionScopeCrossTenantAggregateV1
}

// ReportMaterializationPolicy enables an authorization-scoped materialized
// result in addition to realtime execution. Refresh scheduling is owned by the
// Scheduler definition; this policy owns freshness and retry semantics.
type ReportMaterializationPolicy struct {
	MaximumLagSeconds  int `json:"maximum_lag_seconds"`
	ConsistencyRetries int `json:"consistency_retries,omitempty"`
}

type ReportEvidenceRequirement struct {
	ObjectKey              string   `json:"object_key"`
	MinimumRecords         int      `json:"minimum_records"`
	RequiredNonEmptyFields []string `json:"required_non_empty_fields,omitempty"`
}

type ReportOperationStateExampleSchema struct {
	Key           string           `json:"key"`
	Name          string           `json:"name,omitempty"`
	I18n          LocalizedTextMap `json:"i18n,omitempty"`
	ObjectKey     string           `json:"object_key,omitempty"`
	FieldKey      string           `json:"field_key,omitempty"`
	TargetValue   any              `json:"target_value,omitempty"`
	ProofKind     string           `json:"proof_kind,omitempty"`
	SeedKey       string           `json:"seed_key,omitempty"`
	SourceActions []string         `json:"source_actions,omitempty"`
	OperatorNote  string           `json:"operator_note,omitempty"`
	Config        map[string]any   `json:"config,omitempty"`
}

type ReportSensitiveFieldPolicySchema struct {
	Key              string           `json:"key"`
	Name             string           `json:"name,omitempty"`
	I18n             LocalizedTextMap `json:"i18n,omitempty"`
	ObjectKey        string           `json:"object_key,omitempty"`
	Fields           []string         `json:"fields,omitempty"`
	Sensitivity      string           `json:"sensitivity,omitempty"`
	ReadPolicy       string           `json:"read_policy,omitempty"`
	WritePolicy      string           `json:"write_policy,omitempty"`
	ExportPolicy     string           `json:"export_policy,omitempty"`
	ApprovalRequired bool             `json:"approval_required,omitempty"`
	Watermark        bool             `json:"watermark,omitempty"`
	AuditEvent       string           `json:"audit_event,omitempty"`
	Reason           string           `json:"reason,omitempty"`
	Config           map[string]any   `json:"config,omitempty"`
}

type ReportExportControlSchema struct {
	Key                      string                          `json:"key"`
	Name                     string                          `json:"name,omitempty"`
	I18n                     LocalizedTextMap                `json:"i18n,omitempty"`
	ReportKey                string                          `json:"report_key,omitempty"`
	SourceObjects            []string                        `json:"source_objects,omitempty"`
	SensitiveSourceObjects   []string                        `json:"sensitive_source_objects,omitempty"`
	SensitiveFieldPolicyKeys []string                        `json:"sensitive_field_policy_keys,omitempty"`
	ObjectExportPolicyKeys   []string                        `json:"object_export_policy_keys,omitempty"`
	ApprovalRequired         bool                            `json:"approval_required,omitempty"`
	MaskingRequired          bool                            `json:"masking_required,omitempty"`
	Watermark                bool                            `json:"watermark,omitempty"`
	AuditObject              string                          `json:"audit_object,omitempty"`
	DownloadObject           string                          `json:"download_object,omitempty"`
	RecordMapping            ReportExportRecordMappingSchema `json:"record_mapping"`
	MaxRows                  int                             `json:"max_rows,omitempty"`
	// DownloadTTLSeconds is authored by each business export control. Report and
	// Runtime validate the duration, but do not impose a product-specific maximum.
	DownloadTTLSeconds int64          `json:"download_ttl_seconds,omitempty"`
	Reason             string         `json:"reason,omitempty"`
	Config             map[string]any `json:"config,omitempty"`
}

// ReportExportRecordMappingSchema binds the generic governed export workflow
// to project-owned audit/download objects without assuming business field
// names. Required fields are validated against the referenced object schemas;
// optional download fields are written only when explicitly declared.
type ReportExportRecordMappingSchema struct {
	AuditReportKeyField      string   `json:"audit_report_key_field"`
	AuditRequesterField      string   `json:"audit_requester_field"`
	AuditStatusField         string   `json:"audit_status_field"`
	AuditPreparedStatuses    []string `json:"audit_prepared_statuses"`
	AuditPreparedStatus      string   `json:"audit_prepared_status"`
	AuditDownloadedStatus    string   `json:"audit_downloaded_status"`
	AuditDeniedStatus        string   `json:"audit_denied_status"`
	AuditExpiredStatus       string   `json:"audit_expired_status"`
	AuditRowCountField       string   `json:"audit_row_count_field"`
	AuditScopeHashField      string   `json:"audit_scope_hash_field"`
	DownloadAuditField       string   `json:"download_audit_field"`
	DownloadFilenameField    string   `json:"download_filename_field"`
	DownloadContentHashField string   `json:"download_content_hash_field"`
	DownloadExpiresAtField   string   `json:"download_expires_at_field"`
	DownloadJobIDField       string   `json:"download_job_id_field,omitempty"`
	DownloadWatermarkedField string   `json:"download_watermarked_field,omitempty"`
	DownloadNumberField      string   `json:"download_number_field,omitempty"`
}
