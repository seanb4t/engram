# Spec Delta

## MODIFIED Requirements

### Requirement: Recall payload indexes ensured on every provisioning

engram SHALL ensure its recall payload indexes on every provisioning of a collection, creating any that are missing and leaving existing ones intact. It SHALL NOT require a data migration to add an index to an existing collection.

#### Scenario: Existing collection missing an index

- **WHEN** an existing collection lacks one of the recall payload indexes (`owner`, `scope`, `created_at`, `short_id`, `schema_version`, `tags`, `visibility`, `superseded_by`, `archived_at`, `not_before`, `not_after`, `due_noticed_kind`, `due_ack_kind`, `due_done_at`, `former_scopes`) and the collection is provisioned
- **THEN** the missing index exists afterwards, and the existing indexes and stored records are unchanged

#### Scenario: All indexes already present

- **WHEN** every recall payload index already exists and the collection is provisioned
- **THEN** provisioning succeeds without error
