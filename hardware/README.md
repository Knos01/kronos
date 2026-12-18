# Printed parts

Final 3D models of Kronos, ready to open in a slicer (Chitubox for the resin
printer, any slicer for PLA). A model is replaced when a newer version is
final. The owner reviews each model in the slicer.

## Fit test plates (`models/`)

Flat 3 mm plates with round holes, each labelled with its diameter. Print them
first to learn which hole fits the button, before any enclosure is designed.
Two families cover the usual arcade button sizes.

| File | Holes (mm) | Size (mm) |
| --- | --- | --- |
| `fit-test-24mm.stl` | 24.0, 24.2, 24.4, 24.6 | 73.2 x 73.2 x 3 |
| `fit-test-30mm.stl` | 30.0, 30.3, 30.6 | 123.8 x 46.6 x 3 |

The plates lie flat with the engraved labels facing up. Press a button into
each hole: it must go in without force and stay in place. Record which
diameter fits for each material, because that number sets the enclosure.

## What was checked

Each file was checked before it was added: the mesh is closed (every edge is
shared by two triangles), its volume is positive, and its size matches the
table. This is a structural check, not a fit test. Only a printed part shows
whether a button fits.
