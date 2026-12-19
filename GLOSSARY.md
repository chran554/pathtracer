# Pathtracer glossary

## Domain

- **Bounding box (AABB)** — A box that encloses an object or group and lines up with the scene’s coordinate axes. A ray that misses the box also misses everything inside.
- **Cosine-weighted sampling** — A way to choose a direction over a hemisphere. Directions near the surface normal are more likely. Their probability density follows the cosine of the angle to the normal.
- **Draw** — A random choice from a distribution. For example, two draws can set the two angles of a sampled direction.
- **Handedness (left-handed and right-handed coordinates)** — The direction of the positive Z axis once X and Y are fixed. With X pointing right and Y up, positive Z points away from you in the renderer’s left-handed system and toward you in a right-handed system.
- **Hemisphere** — Half a sphere. At a surface point, the hemisphere around the normal covers all directions on that side of the surface.
- **Intersection (hit)** — A point where a ray meets a surface. The closest hit ahead of the ray’s origin is the first surface it encounters.
- **Normal** — A direction perpendicular to a surface. A unit normal has length one.
- **Pixel** — One cell in the rendered image. Its color is estimated from camera samples.
- **Primitive** — A basic shape the renderer can test a ray against, such as a sphere or a triangle.
- **Ray** — A straight line extending from a starting point (the origin) in one direction (the heading).
- **Sample** — One value used in an estimate or lookup. A camera sample estimates light for a pixel. A texture sample reads a value at a texture coordinate.
- **Texel** — One stored value in a texture image. A single texture sample can blend several texels.
- **Texture** — An image that varies a material property across a surface, such as the color of a brick or the roughness of its mortar.
- **Texture type** — The property a texture controls. The renderer supports albedo, normal, roughness, transparency, metallicness, and coverage maps.
- **Vertex** — A corner of a polygon. It has a position and can also carry a normal or texture coordinates.
- **View distance (view plane distance)** — The distance from the camera origin to its image plane. Increasing `Camera.ViewPlaneDistance` narrows the field of view for a fixed image size.
- **World space** — The coordinate system shared by all objects and cameras in a scene.

## Scene construction and files

- **Animation** — A set of frames with the same output resolution. A still image uses one frame.
- **Facet** — A flat polygonal face defined by its vertices.
- **Facet structure** — A mesh of facets. It can contain smaller groups with their own materials.
- **Frame** — The camera, root scene node, and optional world medium used to render one image.
- **Render archive (`.render.zip`)** — The file a scene generator writes and the renderer reads. It bundles frames, geometry, materials, and resources such as texture images. [Render archive format](internal/pkg/renderfile/)
- **Scene generator** — A Go program under `cmd/scene/` that builds a scene and writes its render archive.
- **Scene node** — A group of spheres, facet structures, and child nodes that share a bounding box.

## Camera and light sampling

- **Anti-aliasing** — Sampling different positions within a pixel and averaging their colors to smooth jagged edges.
- **Aperture** — The camera opening through which rays pass. A wider opening increases blur away from the plane of focus.
- **Bounce** — A step in a light path when a surface reflects or transmits a ray. `Camera.RecursionDepth` limits how many steps the renderer follows.
- **BRDF (bidirectional reflectance distribution function)** — Describes how strongly a surface reflects light from one direction into another.
- **Depth of field** — The range of distances that appear sharp. `Camera.FocusDistance` sets the distance along the camera heading where objects are in focus. [Depth-of-field examples](documentation/functionality/dof/dof.adoc)
- **Importance sampling** — Choosing samples more often where the renderer expects more light to contribute, then accounting for those probabilities in the estimate.
- **Mixture PDF** — The density for a sampler that first chooses among several proposals. Each proposal’s density is weighted by its chance of being chosen, so overlapping target cones both count.
- **Monte Carlo integration** — Estimating a total, such as the light reaching a pixel, by averaging contributions from random samples.
- **Multiple importance sampling (MIS)** — Combining samples from different methods. Each sample’s weight accounts for how likely each method was to choose its direction.
- **Next-event estimation (NEE)** — At a diffuse bounce, the renderer samples an extra direction toward a marked region, such as a lamp inside a `NEEBoundingSphere`. What the ray actually hits determines its contribution.
- **Path throughput** — The accumulated RGB weight that scales light found along a path. It combines surface scattering, absorption along each segment, and corrections for how the path was sampled.
- **Path tracing** — Estimating the light reaching the camera by following rays through successive bounces. This captures effects such as light from a colored wall tinting a nearby object.
- **Power heuristic** — The renderer’s rule for weighting MIS samples. It squares each proposal’s density for the sampled direction and gives each proposal its share of the total.
- **Probability density function (PDF)** — For directions, the PDF gives probability per unit solid angle. Integrating it over a cone gives the chance that a sampled ray points into that cone.
- **Proposal** — A rule for drawing a sample, such as choosing a bounce direction around the surface normal or toward a lamp.
- **Russian roulette** — A way to randomly stop long scattering paths inside a rough surface or thin wall. Surviving paths get extra weight to preserve the average contribution.
- **Samples per pixel** — The number of camera samples averaged for one pixel, set by `Camera.Samples`. More samples generally reduce grain in the image.
- **Solid angle** — How much of the view an object covers from a point, measured in steradians (sr). A hemisphere covers 2π sr.
- **Target cone** — The directions from a surface point outside a target sphere that would hit the sphere. The guided sampler draws uniformly within this solid angle.

## Materials and textures

- **Albedo** — The base surface color after texture tinting, expressed in linear RGB. It colors diffuse reflection and sets a metal’s head-on reflection color.
- **Barycentric coordinates** — Three weights that locate a point on a triangle and add up to one. The renderer uses them to blend the vertices’ UV coordinates at a hit.
- **Bitangent (B)** — The second axis along the surface, perpendicular to the tangent. It gives the direction of positive Y in a tangent-space normal map.
- **Coverage** — The chance that a thin surface is present at a sampled point. A ray through a hole in a leaf mask continues past the leaf.
- **Dielectric** — A material that does not conduct electricity, such as glass or plastic. Its surface can reflect light, and light entering it can scatter or pass through.
- **Diffuse reflection** — Light scattered back over a range of directions, as on a matte wall.
- **Emission** — Light a surface gives off. `Material.Emission` sets its color and intensity, and albedo tints the result.
- **Geometric normal** — The direction perpendicular to the actual surface. It determines which side of a boundary a ray crosses.
- **GGX** — A distribution describing how microfacets tilt across a rough surface. A wider spread of tilts produces broader highlights.
- **Glossy reflection** — Reflection concentrated around the mirror direction. It produces highlights like the glint on polished plastic.
- **Image projection** — A mapping from a position in the scene to a position in a texture. It can project an image along parallel lines or wrap it around a cylinder or sphere.
- **Isotropic roughness** — Roughness that is the same in every direction along the surface. The renderer uses this form of GGX.
- **Metallicness** — The first value in `Material.M(metallicness, roughness)`. Zero gives a dielectric surface, one gives a metal, and intermediate values mix the two.
- **Microfacet** — A tiny, locally flat patch in the model of a rough surface. Its tilt determines how a ray reflects or refracts there.
- **Multiple scattering** — A ray encounters several microfacets before it leaves the rough surface. The renderer counts the whole sequence as one scene bounce.
- **Normal map** — A texture whose red, green, and blue channels encode the X, Y, and Z components of a shading normal in tangent space. Tilting the normal gives a surface the appearance of bumps or grooves.
- **Normal map convention (OpenGL or DirectX)** — The sign used for the green channel. A high green value tilts the normal toward the bitangent in OpenGL and away from it in DirectX.
- **Normal map strength** — How strongly the map tilts the shading normal. The renderer scales the two components along the surface before restoring the normal to unit length.
- **Roughness** — The second value in `Material.M(metallicness, roughness)`. Zero gives sharp reflections and refractions. Higher values spread light over a wider range of directions. [Metallic–roughness materials](documentation/functionality/metallic-roughness.md)
- **Scattering lobe** — The pattern of outgoing light from one type of scattering for a given incoming direction. On glossy paint, the glossy lobe gives the highlight and the diffuse lobe gives the broad base color.
- **Shading normal** — The direction used to calculate how light scatters at a hit. Blending normals across a facet can make a mesh look smooth.
- **Smith model** — Describes how microfacets hide one another. The renderer uses it to sample whether a ray hits another microfacet or escapes.
- **Tangent (T)** — The axis along the surface that follows the texture’s U direction. It gives the direction of positive X in a tangent-space normal map.
- **Tangent space (TBN basis)** — A coordinate system attached to a surface point. Its X, Y, and Z axes are the tangent, bitangent, and shading normal. The renderer uses these axes to turn a normal map direction into a world-space direction.
- **Texture filtering** — How the renderer reads a texture between texel centers. Nearest-neighbor selects one texel, bilinear blends four, and bicubic blends sixteen.
- **Texture mapping** — Assigning a location in a texture to each point on a surface, using vertex UVs or an image projection.
- **Texture tiling (repeat)** — Repeating an image along U or V to cover a larger surface. Mirrored tiling reverses every other copy along the chosen axis.
- **UV coordinates** — Two numbers locating a point in a texture image. On a facet, the renderer blends the vertices’ UV coordinates to find the texture value at the hit.
- **Visible normal sampling** — Choosing a microfacet normal according to how much area that facet presents to the incoming ray. Edge-on facets are less likely to be sampled.

## Transmission and media

- **Beer–Lambert attenuation** — Light fades as it travels through an absorbing medium. Each color channel keeps a fraction `exp(-σₐ × d)`, where `σₐ` is absorption per scene unit and `d` is distance traveled. [Absorption inside filled materials](documentation/functionality/beer-attenuation.md)
- **Fresnel reflectance** — The fraction of incoming light a boundary reflects at a given angle. A smooth air–glass boundary reflects about 4% head-on for glass with an index of 1.5, and more at grazing angles.
- **Index of refraction (IOR)** — The ratio of light’s speed in a vacuum to its speed in a medium. The indices on either side of a boundary determine how light bends as it crosses.
- **Medium** — The substance a ray travels through, such as air, water, or glass. Its optical properties determine refraction at its surface and absorption along the path inside.
- **Medium stack** — The renderer’s ordered list of media enclosing a ray. The top entry is the current medium. For a camera inside nested objects, `Camera.InitialMedia` lists their materials from outermost to innermost.
- **Refraction** — A change in the direction of transmitted light as it crosses between media with different indices of refraction.
- **Solid boundary** — A closed surface enclosing a medium. When `Material.SolidObject` is set, a ray that crosses the surface enters or leaves that medium.
- **Thin wall** — A surface that models two faces at one hit, like a thin pane of glass. Light passing through both faces emerges into the original medium.
- **Transmission** — Light passing through a surface to the other side.
- **World medium** — The medium outside all bounded objects. `Frame.WorldMedium` defaults to air with no absorption.
