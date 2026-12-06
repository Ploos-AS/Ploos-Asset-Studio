# Image workflow and optional processing extensions

Asset Studio manages creative production rather than replacing creative editors. External tools such as Canva, GIMP, Inkscape, Krita and Upscayl are the default for editing, design and upscaling. No mandatory integration or dependency on any external tool.

## MVP
Preserve immutable originals. Import externally edited derivatives as new versions with parent ID, digest, operation, tool/model version when known, parameters when available, actor and UTC timestamp. Unknown provenance must remain explicit. Support preview and thumbnails, dimensions and transparency inspection, product-specific print validation, format conversion and conventional resizing for export. Export transformations must not overwrite originals or editable versions. DPI metadata alone does not improve resolution. Require human quality and rights review before commercial export. Support only explicitly validated formats; native project files and SVG ingestion require separate format/security design.

## Optional future processing extensions
AI upscaling, background removal, vectorization, cropping, trimming, canvas changes and batch processing may be provided by optional local or remote workers. No integrated creative editor, drawing tools or layer editor planned. Go core remains lightweight and independent of GPU, Python and model dependencies. Candidate tools include libvips, ImageMagick, Real-ESRGAN and rembg; no selection yet. Verify tool and model licenses before distribution or commercial use. Explicit consent before transmitting private assets. Enforce byte/pixel/output limits, concurrency limits, timeouts, cancellation, private temporary files, atomic publication and output validation. No shell interpolation of user inputs. Failed jobs must not publish incomplete versions.

## Verification
Test original preservation, lineage, duplicate outputs, transparency, limits and review invalidation. No claim of print readiness without product-specific checks. Optional processing is not an MVP release gate.
