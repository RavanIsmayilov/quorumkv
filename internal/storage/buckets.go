package storage

var (
	BucketRecords     = []byte("records")
	BucketNamespaces  = []byte("namespaces")
	BucketMeta        = []byte("meta")
	BucketIdempotency = []byte("idempotency")
	BucketTokens      = []byte("tokens")
	BucketTTLIndex    = []byte("ttl_index")
)

var (
	MetaKeyRevision      = []byte("global_revision")
	MetaKeySchemaVersion = []byte("schema_version")
	MetaKeyAppliedIndex  = []byte("applied_index")
)

const KVSchemaVersion uint32 = 1
