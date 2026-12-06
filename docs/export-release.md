# Local export release policy

POST /api/v1/exports accepts listing_id, channel_id and territory as JSON. The production LocalSecurity wrapper requires a configured password, Basic authentication, exact local Host and Origin, and X-Asset-Studio-Write: 1. Never expose the bare AssetHandler remotely.

Authorization is evaluated against the database snapshot established by the first authorization query, with a final time-based check before transaction commit. Revocations committed before that snapshot deny release. Later revocations apply to subsequent snapshots; they cannot recall an in-flight or already downloaded bundle. This is snapshot authorization, not a guarantee of approval at the instant of network delivery.

One export per handler may run at a time. A 30-second context bounds database operations but does not forcibly interrupt image decoding or compression. Failures return no ZIP. No automatic publication is performed. Evidence ingestion, end-to-end qualification and durable export audit records remain pending.
