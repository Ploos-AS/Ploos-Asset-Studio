# Image Studio

Integrated non-destructive image processing module. Preserve immutable originals and store derivatives as new versions with parent ID, digest, operation, parameters, tool/model version, actor and UTC timestamp. Support externally edited file import as a derivative as well as internal processing.

## MVP targets
Resize with conventional resampling, crop, trim transparent margins, canvas resize, format conversion, transparency inspection, print dimension validation, optional AI upscale and background removal through worker interfaces. DPI metadata alone does not improve resolution. Require human quality and rights review of derivatives before commercial export. Keep export profiles distinct from editable versions.

## Architecture
Go orchestrates bounded jobs; optional local or remote workers may implement libvips, ImageMagick, Real-ESRGAN, rembg or other tools. These are candidates, not selected dependencies. Verify tool and model licenses separately before distribution or commercial use. No mandatory GPU, network or external AI. Explicit consent before transmitting private assets. Enforce byte/pixel/output limits, concurrency limits, timeouts, cancellation, private temporary files, atomic publication and validation of outputs. No shell interpolation of user inputs. Record failed jobs without publishing incomplete versions.

## Later
Batch processing, before/after previews, vectorization, color adjustment, denoising, retouching and remote GPU scheduling. Test original preservation, lineage, duplicate outputs, transparency, failed jobs, limits and review invalidation. No claim of print readiness without product-specific checks.
