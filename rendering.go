package yui

import (
	"errors"

	"github.com/gogpu/gpucontext"
	"github.com/gogpu/gputypes"
	"github.com/gogpu/ui/core/gpuview"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
	"github.com/gogpu/wgpu"
)

// RepaintBoundary caches the drawing of a component subtree.
func RepaintBoundary(content Component) Component {
	return composition{[]Component{content}, func(_ painters, children []widget.Widget) widget.Widget {
		return primitives.NewRepaintBoundary(children[0])
	}}
}

// TriangleView draws a colored triangle in an offscreen GPU view.
// Position controls the left-to-right travel within the view, from 0 to 1.
func (a *App) TriangleView(width, height int, position state.ReadonlySignal[float64], onError func(error)) Component {
	return nativeFactory(func(_ painters) widget.Widget {
		view := &triangleView{app: a, position: position, onError: onError}
		view.Widget = gpuview.New(gpuview.Size(width, height), gpuview.OnRender(view.render))
		return view
	})
}

type triangleView struct {
	*gpuview.Widget
	app      *App
	position state.ReadonlySignal[float64]
	onError  func(error)
	pipeline *wgpu.RenderPipeline
	failed   bool
}

func (v *triangleView) Mount(ctx widget.Context) {
	v.Widget.Mount(ctx)
	stop := v.position.SubscribeForever(func(float64) { v.Invalidate(); ctx.Invalidate() })
	v.AddBinding(unsubscribeBinding(stop))
}

func (v *triangleView) Unmount() {
	if v.pipeline != nil {
		v.pipeline.Release()
		v.pipeline = nil
	}
	v.Widget.Unmount()
}

func (v *triangleView) Draw(ctx widget.Context, canvas widget.Canvas) {
	v.Widget.Draw(ctx, canvas)
	if v.Texture().IsNil() {
		v.fail(errors.New("this renderer could not allocate a GPU texture"))
	}
}

func (v *triangleView) fail(err error) {
	if v.failed {
		return
	}
	v.failed = true
	if v.onError != nil {
		v.onError(err)
	}
}

func (v *triangleView) render(texture gpucontext.TextureView) {
	if v.failed {
		return
	}
	provider := v.app.backend().GPUContextProvider()
	if provider == nil {
		v.fail(errors.New("this renderer does not expose a GPU device"))
		return
	}
	device := wgpu.DeviceFromHandle(provider.Device())
	if device == nil {
		v.fail(errors.New("the GPU device is unavailable"))
		return
	}
	if v.pipeline == nil {
		pipeline, err := trianglePipeline(device)
		if err != nil {
			v.fail(err)
			return
		}
		v.pipeline = pipeline
	}
	encoder, err := device.CreateCommandEncoder(nil)
	if err != nil {
		v.fail(err)
		return
	}
	pass, err := encoder.BeginRenderPass(&wgpu.RenderPassDescriptor{
		ColorAttachments: []wgpu.RenderPassColorAttachment{{
			View: (*wgpu.TextureView)(texture.Pointer()), LoadOp: gputypes.LoadOpClear, StoreOp: gputypes.StoreOpStore,
			ClearValue: gputypes.Color{R: .04, G: .07, B: .12, A: 1},
		}},
	})
	if err != nil {
		encoder.DiscardEncoding()
		v.fail(err)
		return
	}
	w, h := v.ViewportSize()
	x := float32(max(0, min(1, v.position.Get())))
	pass.SetViewport(gputypes.Viewport{X: x * float32(w) / 2, Width: float32(w) / 2, Height: float32(h), MaxDepth: 1})
	pass.SetPipeline(v.pipeline)
	pass.Draw(gputypes.DrawArgs{VertexCount: 3, InstanceCount: 1})
	if err := pass.End(); err != nil {
		encoder.DiscardEncoding()
		v.fail(err)
		return
	}
	cmd, err := encoder.Finish()
	if err != nil {
		v.fail(err)
		return
	}
	defer cmd.Release()
	if _, err := device.Queue().Submit(cmd); err != nil {
		v.fail(err)
	}
}

func trianglePipeline(device *wgpu.Device) (*wgpu.RenderPipeline, error) {
	shader, err := device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{WGSL: triangleShader})
	if err != nil {
		return nil, err
	}
	defer shader.Release()
	layout, err := device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{})
	if err != nil {
		return nil, err
	}
	defer layout.Release()
	return device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Layout: layout, Vertex: wgpu.VertexState{Module: shader, EntryPoint: "vertexMain"},
		Fragment: &wgpu.FragmentState{Module: shader, EntryPoint: "fragmentMain",
			Targets: []gputypes.ColorTargetState{{Format: gputypes.TextureFormatBGRA8Unorm, WriteMask: gputypes.ColorWriteMaskAll}}},
	})
}

const triangleShader = `
struct VertexOut {
	@builtin(position) position: vec4f,
	@location(0) color: vec3f,
};

@vertex fn vertexMain(@builtin(vertex_index) n: u32) -> VertexOut {
	var points = array<vec2f, 3>(vec2f(0.0, 0.78), vec2f(-0.88, -0.75), vec2f(0.88, -0.75));
	var colors = array<vec3f, 3>(vec3f(0.36, 0.94, 0.8), vec3f(0.23, 0.44, 0.97), vec3f(0.98, 0.59, 0.29));
	return VertexOut(vec4f(points[n], 0.0, 1.0), colors[n]);
}

@fragment fn fragmentMain(input: VertexOut) -> @location(0) vec4f {
	return vec4f(input.color, 1.0);
}
`
