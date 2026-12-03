module windowtesting

go 1.26.5

require (
	ObjectVerticesModule v0.0.0-00010101000000-000000000000
	github.com/go-gl/gl v0.0.0-20260331235117-4566fea9a276
	github.com/go-gl/glfw/v3.3/glfw v0.0.0-20260802143932-8fa725040a18
	github.com/go-gl/mathgl v1.2.0
	shaderpackage v0.0.0-00010101000000-000000000000
)

replace shaderpack => ../shader

replace shaderpackage => ../shader

replace ObjectVerticesModule => ../packages/ObjectVertices

