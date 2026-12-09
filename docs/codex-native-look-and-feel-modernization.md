# GoYUI — Native Look & Feel Modernization

## Remaining work

Windows 11 is the first visual reference. The [backend report](backend-capabilities.md), [native catalog](../README.md#widget-extensions), and [Studio](../examples/showcase/README.md) describe the implemented profiles, controls, and fallback paths.

Keep the public Fluent API, registry, bindings, jobs, widget metadata, and external extension contracts source-compatible. Keep GoYUI pure Go with CGO disabled. Use GoGPU's layout, painting, and event facilities and the pinned compatible backend. New tests require an explicit request. Report observed checks and unresolved gaps.

### Windows preferences and typography

- Verify Windows preference notifications while the window stays focused, including system changes outside the watched registry areas. Verify per-monitor DPI transitions through GoGPU.
- Verify Segoe UI Variable, installed font fallback, and shaping on Windows systems that provide those fonts. Extend system font roles to the remaining control labels and editing paths when GoGPU can measure, draw, and position carets with the same font. Verify Windows accessibility text scaling independently of monitor DPI.
- Review Windows high-contrast variants across all widget states. Use 4.5:1 for normal text and 3:1 for relevant non-text controls as practical targets. Verify reduced motion beyond the progress spinner, including collapsible transitions.

### Controls and backend gaps

- Audit GoGPU's IME composition and single-line read-only input capabilities. Preserve selection, copy, validation, and keyboard focus while extending supported states. Review the error layout and keyboard focus for typed fields, including at high text scale.
- Review checkbox and radio indicator sizing, dropdown popup rows, slider and scrollbar hit targets, and dialog placement against Windows references. Verify popup clipping near each window edge, keyboard selection, default and cancel actions, and focus restoration. Prefer backend metrics or thin adapters where the backend supports them.
- Verify Explorer drag and drop with high-DPI coordinates. Review picker focus restoration and cancellation with a prior nonempty path.
- Replace or refine the documented shared-painter fallbacks in list, tree, table, collapsible, docking, popover and chart paths where backend extension points allow. Review data view density and sort affordances, splitter resize hit zones, and menu shortcuts. Keep caller-provided item dimensions and content geometry authoritative.
- Extend the shared semantic roles for elevation and icons where painters can consume them. Document how invalid, focused, disabled, and selected states combine across profiles.
- Map accessibility and platform limitations for each registered widget, including real screen-reader announcements. The [native catalog](../README.md#widget-extensions) provides the registry IDs and initial appearance coverage. Record upstream candidates and externally verified limitations without changing upstream repositories.

### Studio and acceptance

- Complete the interactive state examples for supported controls. Review normal, hover, pressed, keyboard focus, disabled, selected, invalid, and read-only states where available. Record review results by registry ID for all P1 widgets or identify what prevented verification.
- Complete the Windows screenshot matrix at 100%, 125%, 150%, and 200% DPI in light and dark with standard and compact densities. Include narrow windows, long German and English labels, high contrast, and enlarged text. Record the platform, backend, resolved font, and scale. Compare geometry, focus, clipping, and alignment with the [Windows design guidelines](https://learn.microsoft.com/en-us/windows/apps/design/) and [WinUI Gallery](https://github.com/microsoft/WinUI-Gallery).
- Exercise focused editing and caret selection across appearance changes, viewport scroll preservation, repeated profile switches during a running job, and subscription cleanup. Verify dropdown and app-modal cancellation and keyboard navigation across the remaining controls.
- Review captures from the [Studio capture workflow](../examples/showcase/README.md#build-and-run) before storing a reference set.
- Document any proposed migration before changing the default profile to System.

### Later profiles

After Windows acceptance, develop a macOS desktop profile based on the [Apple Human Interface Guidelines](https://developer.apple.com/design/human-interface-guidelines/) and an Adwaita-based Linux profile using the [GNOME Human Interface Guidelines](https://developer.gnome.org/hig/). Document Wayland, X11, and native dialog capability gaps. Consider dvsplit only as a separate repository change with authorization.
