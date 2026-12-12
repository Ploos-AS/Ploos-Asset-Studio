# Dark Tomorrow wallpaper pilot

This local CLI handles CAC-PW-001 only. It never contacts Drive or Gumroad.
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

Inspect **all twenty** private delivery files at full size in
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

## Schema v1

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
and transformation. No database migration, server job or external adapter
is required. To roll back, revert the CLI and remove only unwanted pilot
snapshots, reviews and ZIPs. Keep shared originals, including any imported
before a failed run. Do not delete the existing SQLite database.

Run `go test -race -cover ./...` for routine checks. Run
`FULL_WALLPAPER_TEST=1 go test -count=1 ./internal/wallpaper` for the
20-master end-to-end test at production minimum resolution.
