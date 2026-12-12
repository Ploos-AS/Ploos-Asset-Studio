# Wallpaper collections

The local CLI supports the original CAC-PW-001 workflow and [v2 profiles](#schema-v2). Only the separate [Drive command](#optional-drive-sync) uses a network.
Work on a private local copy. Keep the trusted private data root (0700) outside
the collection and away from shared folders. Use a patched Go 1.26 toolchain.

```sh
go build -o /tmp/studio ./cmd/ploos-asset-studio
src=./DarkTomorrow
data=./private
/tmp/studio wallpaper --data "$data" --import-only --dry-run "$src"
/tmp/studio wallpaper --data "$data" --import-only "$src"
# After production and updating the local metadata
/tmp/studio wallpaper --data "$data" --dry-run "$src"
/tmp/studio wallpaper --data "$data" "$src"
```

Import validates the six files and snapshots them byte-for-byte under
`import-<digest>/metadata`, including unknown fields. No status changes occur.
Dry runs validate inputs and compute the digest without writing or checking
existing stored files. A normal render prints native dimensions, crop rectangle,
output dimensions and scale for each master and a final review digest.

Inspect **every delivery** (twenty for the pilot) in the private output at full size in
`review-<digest>/Wallpapers`. Check composition, artifacts, sharpness, clipping,
phone UI clearance, color, rights and absence of logos or watermarks. Check
all three promotional crops and URL legibility, the README and the license.
Reject defects by withholding approval and correcting the inputs. Only after
visual QA, paste the printed digest in place of DIGEST below.

```sh
/tmp/studio wallpaper --data "$data" --approve DIGEST "$src"
```

Approval is an operator attestation, without identity or signing. It covers
the exact metadata, provenance, deliveries and previews. The command rebuilds
the hashes, requires the matching review on disk and verifies every file.
It writes `CAC-PW-001-<digest>.zip` and prints its SHA-256. The ZIP contains
only Wallpapers/CAC-PW-001-001.jpg through 020.jpg, README.txt, LICENSE.txt
and the cover as Collection-Preview.jpg. Entry order and headers are fixed.
The service reopens and checks names, CRCs and SHA-256 before exposing the ZIP.
Identical reruns verify and reuse existing outputs. Pin the same Go and module
versions for byte reproducibility.

## Schema v1 (Dark Tomorrow)

Use regular files directly under the collection directory. Each metadata file
must be nonempty UTF-8 up to 1 MiB. Never include credentials or private notes
in customer documents. Common credential patterns and duplicate JSON keys are
rejected. Screening cannot identify arbitrary secrets in free text.

* **collection.json** requires integer `schema_version` 1, `id` CAC-PW-001,
  `title`, `status`, `count` 20, `target_pixels` [2160,4800], `minimum_pixels`
  [1440,3200], `format` JPEG, `color_space` sRGB, `watermark_preview`
  www.cacotopia.no and `watermark_delivery` false.
  Optional `previews` overrides any defaults with [width,height] in pixels
  (360–4096 per side). Defaults are `cover` [1920,1080], `thumbnail` [1080,1080]
  and `pinterest` [1000,1500]. Each uses a centered fill of the first delivery.
* **manifest.json**, **production-plan.json** and **gumroad.json** require
  `collection_id` CAC-PW-001 and inherit v1 unless explicitly versioned.
  Gumroad requires `published` false, positive integer `price_cents` and
  `currency` usd. Pilot price is 599 cents.
* Manifest and plan each contain an ordered `assets` array with twenty
  entries. Each needs `id` CAC-PW-001-001 through CAC-PW-001-020 and
  `status`. Plan entries require a title. Collection and entry statuses
  accept planned or produced. Mark each produced manually only when complete.
  Every status must be produced for review. A manifest entry looks like

```json
{"id":"CAC-PW-001-001","filename":"CAC-PW-001-001.jpg","status":"produced",
 "source":"CAC-PW-001-001.png","sha256":null,"width":null,"height":null,
 "crop_approved":false,"upscale_approved":false}
```

* Delivery filename must equal the ID plus .jpg. Optional source defaults
  to filename and can use .png with the same stem. Supply lowercase SHA-256
  and native dimensions to pin the master. Null or omitted values are unpinned.
* **README.txt** and **LICENSE.txt** ship verbatim.

## Image policy and storage

Export flattened, physically upright portrait sRGB images. Untagged JPEG
(YCbCr) and 8-bit truecolor RGB PNG are interpreted as sRGB per the collection
declaration. No ICC conversion or automatic rotation occurs. EXIF, profiles,
extra JPEG APP1–15 segments and most ancillary PNG chunks are rejected.
JPEG output uses quality 95 and standard untagged sRGB interpretation.
Limits are 32 MiB, 40 megapixels and 16384 pixels high per master. Exact
duplicate originals or identical encoded deliveries fail. Visual duplicates
need human review.

The largest centered integer 9×20 multiple requires crop approval if any
pixels are removed. Below 1440×3200 after crop always fails. Larger images
are capped at 2160×4800. Between minimum and target the native crop is used
unless upscale approval explicitly requests target size. Promotional resizing
and cropping are separate and require visual review.

The CLI reuses the immutable blob importer under `originals`. Per-build
provenance records bind each source filename and slot to the original hash
and transformation. No database migration or server job
is required. To roll back, revert the CLI and remove only unwanted pilot
snapshots, reviews and ZIPs. Keep shared originals, including any imported
before a failed run. Do not delete the existing SQLite database.

Run `go test -race -cover ./...` for routine checks. Run
`FULL_WALLPAPER_TEST=1 go test -count=1 ./internal/wallpaper` for the
20-master end-to-end test at production minimum resolution.

## Schema v2

No migration is required for v1. Its original directory layout, commands and
20-slot profile remain supported. Use the same six filenames for v2. For example,
a two-image collection can use this collection.json.

```json
{
  "schema_version": 2,
  "brand": "NORTH",
  "id": "NORTH-PW-001",
  "title": "Winter",
  "count": 2,
  "status": "planned",
  "target_pixels": [2160, 3840],
  "minimum_pixels": [1080, 1920],
  "format": "JPEG",
  "color_space": "sRGB",
  "watermark_preview": "North Studio",
  "watermark_delivery": false,
  "previews": {"cover": [1920,1080], "thumbnail": [1080,1080], "pinterest": [1000,1500]}
}
```

* Brand codes are 2–16 uppercase ASCII letters or digits starting with a
  letter. Collection IDs begin with the brand and a hyphen, followed by
  nonempty uppercase alphanumeric segments separated by hyphens, up to
  64 characters total. CAC-PW-001 is reserved for v1. Use unique codes.
* Choose 1–100 ordered slots. Replace CAC-PW-001 everywhere in the v1
  manifest, production plan and Gumroad draft with the new ID. Use suffixes
  -001, -002 and so on. Omit child schema versions or set them to 2.
  Set the draft's positive USD price in cents. Only unpublished drafts pass.
* Target and minimum use the same portrait ratio, minimum width 144,
  maximum height 16384, up to 40 megapixels. Choose sensible commercial
  minimums. The renderer reduces that ratio to integer units and applies
  the same explicit crop and upscale policy as v1. The preview label accepts
  2–40 ASCII letters, digits, spaces, dots or hyphens with alphanumeric ends.
  Preview defaults and limits match v1.
* Use the same wallpaper commands and human QA steps above. V2 artifacts,
  reviews, original blobs and ID-prefixed release ZIPs live under
  `DATA/collections/BRAND_ID/`. Changing even an unknown metadata field
  changes the digest. Inspect every image and approve the new digest.
  Keep releases below 2 GiB and individual outputs at most 64 MiB.

## Optional Drive sync

The default workflow remains offline. Production and live transfer each need
operator approval. These examples describe manual operations only. The CLI
has no scheduler, deletion, remote update or Gumroad publishing operation.

### OAuth and mapping

Enable Google Drive API v3 in your own Google Cloud project. Register a
desktop OAuth client, configure the consent screen and authorize the operator
using a trusted external OAuth helper with PKCE. Prefer
`https://www.googleapis.com/auth/drive.file` for app-created or explicitly
shared/selected files. It may hide existing children, including conflicting
names. Only sync folders with complete visibility. If necessary use
`https://www.googleapis.com/auth/drive.readonly` for existing-folder pulls,
or `https://www.googleapis.com/auth/drive` for existing-folder writes with
explicit administrative approval. Restrict the account to the intended folders.

Inject a short-lived access token into the CLI process via
`PLOOS_DRIVE_ACCESS_TOKEN` from a credential manager. Keep client credentials,
refresh tokens and token renewal outside Studio. Never paste tokens into
commands, source files, mapping files, metadata or logs. Disable shell tracing.
On expiry renew externally and run a new plan. No ChatGPT credentials are used.

Use a trusted private local JSON mapping outside the collection. Copy each
individual child folder ID from Drive. The example IDs below are placeholders.
The [pilot layout](https://drive.google.com/drive/folders/157tmemXHKHNlwm858URczq7M36-umytI)
uses 01 Masters, 02 Wallpapers, 03 Previews, 04 Marketing, 05 Distribution and
06 Metadata. For v1 use brand CAC and ID CAC-PW-001. Never use the parent
folder ID for all six roles.

```json
{
  "Brand":"NORTH", "ID":"NORTH-PW-001",
  "Masters":"example01", "Wallpapers":"example02",
  "Previews":"example03", "Marketing":"example04",
  "Distribution":"example05", "Metadata":"example06"
}
```

Each collection needs six distinct dedicated folders. Verify ownership, sharing,
permissions and empty destinations by hand before first use. Local claims bind
a folder ID to a collection and role within one data root. They cannot detect
a wrong empty folder in a fresh workspace. Use one operator at a time.

### Explicit operations

```sh
map=./private-mapping.json
data=./private
/tmp/studio drive plan pull --map "$map" --data "$data"
/tmp/studio drive pull --map "$map" --data "$data"
src="$data/drive/NORTH_NORTH-PW-001"
/tmp/studio wallpaper --data "$data" --import-only "$src"
```

Pull reads the six metadata files and the exact masters named in the manifest.
Keep originals as regular binary Drive files with SHA-256 available. Google
Docs, shortcuts, nested master folders and extra masters are unsupported.
Planned slots can be missing. Produced slots need masters. Downloads are
bounded, decoded and verified before the staged directory becomes visible.
The snapshot includes private .sync.json with mapping, remote IDs and hashes.
Treat it as immutable. Work in a separate local copy for production edits.
Render and visually approve the release with the wallpaper commands above
using the same source you later supply to push.

```sh
/tmp/studio drive plan push --map "$map" --data "$data" --release DIGEST --select Distribution "$src"
/tmp/studio drive push --map "$map" --data "$data" --release DIGEST --select Distribution "$src"
```

Replace DIGEST with the approved review digest. A comma-separated selection
can include Wallpapers (paid JPEGs), Previews (cover), Marketing (thumbnail
and Pinterest) and Distribution (ZIP). Keep paid folders private. The CLI
re-renders and verifies the matching review and canonical ZIP even for one
preview. It cannot select masters or internal metadata. Promotional filenames
carry the collection ID. A plan or equivalent `--dry-run` reads Drive and
may download files into memory but creates no local files or remote sessions.

### Conflicts, interruptions and rollback

Matching remote names and SHA-256 are skipped. Changed identities, missing
previously sent files, duplicate names, wrong hashes, foreign outputs and
changes to a pulled snapshot block sync. Compare the reported files manually.
Preserve both versions. For revised inputs use a fresh private data root.
For changed outputs select new dedicated empty destinations in the mapping
and plan again. Never bypass a conflict by editing sync records.

Drive permits duplicate names and has no multi-file transaction. The CLI
preflights selected groups, rechecks before create, verifies results and
stores per-file receipts under DATA/drive. Concurrent external writers can
still cause a conflict. On interruption inspect remote files and re-plan.
Successful creations remain. The client uses paginated listings (100 pages
maximum), bounded retries for transient errors, 8 MiB resumable chunks and
session offset probes. Ctrl-C cancels network requests. Sessions are not
persisted across process restarts. After an ambiguous result check Drive
before retrying. There is no automatic remote rollback.

To disable sync, revoke OAuth access and remove the token from the environment.
Back up private state and original blobs. Reverting to v1 leaves existing v1
data intact and v2 directories unused. No SQLite migration is involved.
`go test ./internal/drive...` exercises fake HTTP and in-memory Drive services.
Tests require no network credentials.

## Optional distribution

After visual QA and release, follow the [Gumroad distribution guide](gumroad.md).
The distribution profile lives outside the collection. Neither the wallpaper
command nor Drive sync invokes Gumroad.
