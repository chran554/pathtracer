# NEEBoundingSphere guided path sampling

## Objective

Reduce linear-radiance noise from small emitters at equal render time while preserving the expected image of the existing path tracer, including indirect illumination, transmission, material mixtures, and its finite recursion depth. The extra ray samples a full continuation. An ordinary diffuse ray and a light-seeking ray estimate the same directional integral with multiple importance sampling (MIS).

## Scene authoring and frame preparation

- Define a scene type `NEEBoundingSphere` with `Origin *vec3.T` in scene coordinates and `Radius float64` in scene units. Give both `SceneNode` and `FacetStructure` an optional field named `NEEBoundingSphere`. A scene creator places the target around a region likely to contain a light. It can contain empty space, several surfaces, or no emitter. Any surface reached by a ray can contribute.
- An example attachment is `lamp.NEEBoundingSphere = &scene.NEEBoundingSphere{Origin: &vec3.T{0, 3, 0}, Radius: 0.4}`. Set the coordinates in the same frame as the geometry at the time of attachment. Translating, rotating, flipping, or scaling the owner or any ancestor transforms the center with the same pivot as positions in the scene. A scale multiplies the radius by the largest absolute axis factor. Rotations, flips, and translations preserve the radius. Apply each transform once to shared positions and radii.
- Store the optional target on its original owner in the render archive. Older archives with no field decode with nil targets. A frame's sampling list is derived data. Geometry bounds, acceleration, intersection tests, and material lookup continue to operate solely on scene geometry.
- Before rendering a frame, walk the authored node and facet-structure hierarchies. Reject a missing or nonfinite center, a negative radius, or a nonfinite radius. Identify the frame and owning location in the diagnostic. An absent field and a finite zero-radius target produce no entry. Share the collected positive-radius targets read-only across that frame's workers.
- One active attachment enables guiding automatically. Each entry has probability 1/N, independent of geometry, radiance, visibility, and distance. No per-emitter classification, mesh sampling, power estimate, or per-shading-point eligibility pass is required. With an empty list, use the existing diffuse path and its existing random draws.

## Sampling one direction

Let x be the original surface intersection, c the target center, r its radius, and d the distance from x to c. Classify and evaluate directions at x. The offset used to launch a transport ray comes later.

| Location of x | Solid angle Ω | Direction distribution |
| --- | --- | --- |
| Outside, d > r | 2π(1 − √(1 − (r/d)²)) | Uniform in the cone about (c − x)/d |
| On the surface, d = r | 2π | Uniform on the hemisphere pointing toward c |
| Inside, d < r | 4π | Uniform on the full sphere, including at the center |

For an exterior cone set s = r/d and h = s²/(1 + √(1 − s²)). This gives h = 1 − cos(α) without subtracting nearly equal numbers for distant small lights. For the inward hemisphere use h = 1, and for the full sphere use h = 2 and any fixed axis. Draw independent uniform u,v in [0,1). Set t = u h, cos(θ) = 1 − t, sin(θ) = √(t(2 − t)), and azimuth = 2πv. Rotate the resulting local unit direction into the cone's coordinate system. The density inside this domain is 1/(2πh) per steradian. Cone containment is an angular test at x and requires no ray–sphere intersection.

For **each** sampled direction ω, evaluate the complete light-seeking density

    q(ω | x) = (1/N) Σⱼ 1[ω is in domain j at x] / Ωⱼ.

Both sampling and density evaluation use the same domain definitions. This naturally handles overlapping, nested, and identical cones. Use all registered targets in N, including those behind the surface or blocked by geometry. A direction outside the diffuse support contributes zero. There is one draw with no retry, pruning, or renormalization at the horizon.

## Transport at a diffuse split

1. On an ordinary path use the renderer's normal material/lobe selection. Trigger the split when the diffuse lobe is selected, even if its direction sample is subsequently clipped. Smooth, glossy, reflected, and transmitted events retain their existing handling and can lead to later diffuse events.
2. Draw the ordinary cosine-weighted diffuse direction over its usual domain independently of the light-seeking draw. For the guide, draw one target uniformly and one direction in its domain. Directions inside an accepted cone remain available to both techniques. Check both geometric and shading hemispheres as required by the diffuse evaluator.
3. For each direction use p, the existing **conditional** diffuse density per steradian, and q from the target mixture. In this renderer a supported direction has p = cos(θ_shading)/π. Geometric clipping is a zero-contribution event. Keep the existing branch-selection compensation, evaluate outgoing Fresnel and other direction-dependent factors separately for each direction, and retain the current attenuation, albedo, and alpha conventions.
4. For one sample from each technique, the power weights at a common direction are w_d = p²/(p²+q²) and w_g = q²/(p²+q²). Evaluate each weight at its own sampled direction. If F(ω) is incoming radiance times the directional diffuse scattering term and cosine, accumulate w_d F(ω_d)/p(ω_d) + w_g F(ω_g)/q(ω_g). Skip zero contributions before division. Equivalently, reuse the existing diffuse throughput and apply w_d on the ordinary ray and (p/q)w_g on the guide, evaluated at their respective directions. Avoid overflow or loss of precision in narrow cones.
5. The ordinary continuation can launch more guides at later diffuse bounces. The extra ray traces the complete scene using the ordinary material sampler at all later vertices and launches zero further guides. Both branches start from the same incident medium state and depth, with independent mutable medium stacks if needed, and both consume one bounce. Preserve the renderer's ray-origin offset and recursion limit. A missed emitter, intervening surface, or empty target still produces the radiance the complete path would return.
6. Sum the two contributions with no division by two. Accumulate local emission once and apply inbound medium attenuation to the combined radiance as usual. Preserve the existing coverage/alpha semantics. When one sample is rejected the other still contributes independently.

The two MIS weights add to one wherever the directional integrand contributes. Taking expectations cancels the sampling densities in each term, so their sum integrates the same radiance as the original estimator. The square exponent controls the allocation between estimators. Multiplying raw incoming radiance by Ω/(2π) alone would omit the directional material and cosine factors.

## Verification

- Round-trip both owner types in nested scene archives and load archives where the optional fields are absent. Check direct and parent transforms, shared positions, and max-axis scaling. Validate malformed targets before tracing and check inactive frames.
- Exercise exterior, boundary, interior, and overlapping domains, including a distant narrow cone. Check diffuse support and MIS evaluation for both sampled directions.
- For an analytic brightness test, place a unit-radiance sphere of radius r on the normal of a white Lambertian receiver at center distance d, with black surroundings. Use equal material and medium indices to eliminate coating reflection. Expected radiance is (r/d)². Compare ordinary, one-target, and overlapping-target estimates with the reference using a fixed seed and a tolerance based on the measured standard error. Add a transmitting surface between receiver and emitter to exercise full-path returns.
- To evaluate noise, render the same small-emitter scene with and without a target for equal wall-clock budgets across several seeds, accounting for the cost of the extra paths. Compare the resulting linear RGB images against a reference and report the time, sample counts, and error metric. The performance claim applies to this scene and hardware; target placement affects the variance elsewhere.

### Reproducing the measurements

From the repository root with the Go toolchain declared in `go.mod`, run:

```sh
go test ./cmd/pathtracer -run '^TestNEEMeanRadiance$' -count=1 -v
go test ./cmd/pathtracer -run '^$' -bench '^BenchmarkNEEEqualTimeImage$' -benchtime=1x -cpu=1 -count=1 -v
make all
```

The brightness test used 80,000 paths per case. The expected linear radiance was 0.04.

| Setup | Mean | Estimated standard error |
| --- | ---: | ---: |
| Ordinary | 0.0399750 | 0.000693 |
| One target | 0.0400036 | 0.00000140 |
| Two partially overlapping targets | 0.0399510 | 0.0000852 |
| Same targets with a transmitting surface | 0.0399505 | 0.0000856 |

The equal-time comparison rendered a 12 × 12 orthographic view of a white Lambertian plane lit by an RGB (8, 4, 2) sphere of radius 0.3. Each method received 300 ms per seed on one Apple M1 Pro CPU core. Each sampling pass completed before timing stopped (300.0–300.1 ms observed). The metric is root-mean-square error across all linear RGB pixel channels against the analytic image. The benchmark also checks a separately seeded, 16,384-samples-per-pixel reference against the analytic solution.

| Seed | Ordinary primary paths | Guided primary paths | Ordinary RMSE | Guided RMSE |
| ---: | ---: | ---: | ---: | ---: |
| 17 | 818,208 | 377,280 | 0.00421479 | 0.00000717 |
| 61 | 753,696 | 361,728 | 0.00485936 | 0.00000790 |
| 103 | 782,784 | 363,600 | 0.00463385 | 0.00017401 |
| 241 | 827,280 | 368,784 | 0.00402598 | 0.00000680 |

Guiding reduced RMSE on all four seeds against both references despite completing fewer primary paths. The independently sampled reference had RMSE 0.00000336 against the analytic image. Sample counts and error ratios vary with timing and hardware.
