package main

import (
	"runtime"
	"unsafe"
	"fmt"
	"math"
	// "log"

	//my modules
	"shaderpackage"
	"CameraEngine"
	"ObjectVerticesModule"
	// "MatricesModule"
	// "VectorsModule"
	//opengl
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/gl/v4.1-core/gl"
	glm "github.com/go-gl/mathgl/mgl32"
)

// Lock thread
func init() {
	runtime.LockOSThread()
}

// my classes and funcs
type Shader = shader.Shader
var NewShader = shader.NewShader



var (
	startpos = [3]float32{0,1,-3}
	startang = [2]float32{0,0}
	keys [1024]bool
)


var (
	modelLoc      int32
	viewLoc       int32
	projLoc       int32
	projMatrix    glm.Mat4
)


var CAMFOV float32 = 40
var movementspeed float32 = 2
var sensitivity float32 = .005

var lastmousex float64 = 0
var lastmousey float64 = 0


var Camera = CameraEngine.CreateCamera(startpos, startang)

var cubepositions = []glm.Vec3{
	glm.Vec3([]float32{0.0,  0.0,  0.0}), 
    glm.Vec3([]float32{0.0,  5.0, -15.0}), 
    glm.Vec3([]float32{-1.5, -2.2, -2.5}),  
    glm.Vec3([]float32{-3.8, -2.0, -12.3}),  
    glm.Vec3([]float32{ 2.4, -0.4, -3.5}),  
    glm.Vec3([]float32{-1.7,  3.0, -7.5}),  
    glm.Vec3([]float32{ 1.3, -2.0, -2.5}),  
    glm.Vec3([]float32{ 1.5,  2.0, -2.5}), 
    glm.Vec3([]float32{ 1.5,  0.2, -1.5}), 
    glm.Vec3([]float32{-1.3,  1.0, -1.5}),
}

var colours = map[int][]float32{
	0 : {1, 0, 0},
	1 : {0, 1, 0},
	2 : {0, 0, 1},
	3 : {1, 1, 0},
	4 : {0, 1, 1},
	5 : {1, 0, 1},
	6 : {1, 1, 1},
	7 : {1, 0, 0},
	8 : {0, 1, 0},
	9 : {0, 0, 1},
	10 : {1, 1, 0},
	11 : {0, 1, 1},
}

// make sure trianglenum * spacing < 2, implement sanity check
var trianglenum int32 = 4

var w, h float32 = 800, 600



func main() {
	
	

	err := glfw.Init()
	if err != nil {
		fmt.Print("Failed initialising glfw \n")
		
		panic(err)
	}
	defer glfw.Terminate()

	glfw.DefaultWindowHints()

	glfw.WindowHint(glfw.Resizable, glfw.True)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)


	window, err := glfw.CreateWindow(int(w), int(h), "shadertest", nil, nil)
	if err != nil {
		panic(err)
	}	

	window.MakeContextCurrent()
	window.SetInputMode(glfw.CursorMode, glfw.CursorDisabled)

	if err := gl.Init(); err != nil {
		panic(err)
	}

	shaderProgramObject  := NewShader("main/shaderfiles/vertexfile.vshader", "main/shaderfiles/fragmentfile.fshader")
	shaderProgram := shaderProgramObject.ID
	
	vertices := ObjectVertices.SetCubeColour(ObjectVertices.Cube, colours)
	
	shaderProgramObject.Use()

	modelLoc = gl.GetUniformLocation(shaderProgram, gl.Str("model\x00"))
	viewLoc = gl.GetUniformLocation(shaderProgram, gl.Str("view\x00"))
	projLoc = gl.GetUniformLocation(shaderProgram, gl.Str("projection\x00"))
	projMatrix = glm.Perspective(Rad(CAMFOV), w/h, .1, 100)
	
	UpdateView()

	var VBO, VAO uint32
	gl.GenVertexArrays(1, &VAO)
	gl.GenBuffers(1, &VBO)
	// gl.GenBuffers(1, &EBO)

	gl.BindVertexArray(VAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)

	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, unsafe.Pointer(&vertices[0]), gl.STATIC_DRAW)

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 24, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	
	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 24, gl.PtrOffset(12))
	gl.EnableVertexAttribArray(1)

	
	
	window.SetFramebufferSizeCallback(framebuffer_size_callback)
	window.SetKeyCallback(keyCallback)
	window.SetCursorPosCallback(mouseCallback)
	window.SetMouseButtonCallback(mouseButtonCallback)

	lastmousex, lastmousey = window.GetCursorPos() 
	
	var lastframe float32 = 0
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)

	// gl.Enable(gl.CULL_FACE)
	// gl.CullFace(gl.BACK)

	for !window.ShouldClose() {

		timenow := float32(glfw.GetTime())
		deltatime := timenow - lastframe
		lastframe = timenow

		// fmt.Printf("%v  ", 1/deltatime)

		processInput(window, deltatime)
		
		
		gl.ClearColor(.2, .2, .2, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

		shaderProgramObject.Use()
		UpdateView()
		
		gl.BindVertexArray(VAO)
		// gl.DrawElements(gl.TRIANGLES, trianglenum * 3.0, gl.UNSIGNED_INT, gl.PtrOffset(0))
		for i := 0; i < len(cubepositions); i++ {
			angle := float32(i * 10)
			cubemat :=  glm.Translate3D(cubepositions[i][0], cubepositions[i][1], cubepositions[i][2])
			cubemat = cubemat.Mul4(RotationMatrix(angle, angle, angle))
			gl.UniformMatrix4fv(modelLoc, 1, false, &cubemat[0])
			gl.DrawArrays(gl.TRIANGLES, 0, int32(len(vertices))/6)
		}

		window.SwapBuffers()
		glfw.PollEvents()
	}

	gl.DeleteVertexArrays(1, &VAO)
	gl.DeleteBuffers(1, &VBO)
	// gl.DeleteBuffers(1, &EBO)
	shaderProgramObject.End()
}

func UpdateView() {

	eye := glm.Vec3{Camera.Position.X, Camera.Position.Y, Camera.Position.Z}
	
	
	target := eye.Add(glm.Vec3{Camera.LookVector.X, Camera.LookVector.Y, Camera.LookVector.Z})
	
	
	up := glm.Vec3{Camera.UpVector.X, Camera.UpVector.Y, Camera.UpVector.Z}
	
	
	
	viewmatrix := glm.LookAtV(eye, target, up)

	gl.UniformMatrix4fv(viewLoc, 1, false, &viewmatrix[0])
	gl.UniformMatrix4fv(projLoc, 1, false, &projMatrix[0])
}


// func TransformScene() {

// }

// if not working change n int parameter to float32
// returns verticies and indiecs to be sent to vbo and ebo respectvley
func DrawNTriangles(n float32, spacing float32) ([]float32, []uint32) {
	width := (2-spacing)/n - spacing
	vertices := []float32{}
	indices := []uint32{}



	for i := 0; i < int(n); i++ {
		
		trueoffset := CalculateOffset(i, width, spacing)
		vertices = append(vertices, trueoffset...)
		indices = append(indices, uint32(i * 3), uint32(i * 3 + 1), uint32(i * 3 + 2))
		
	}
	fmt.Printf("%v ", indices)
	fmt.Printf("%v ", vertices)
	return vertices, indices
}

func GetNamePointer(s string) (* byte) {
	return &([]byte(s + "\x00"))[0]
}

func CalculateOffset(i int, width float32, spacing float32) ([]float32){
	offset := -1.0 + spacing + (spacing + width) * float32(i)
	// fmt.Printf("%v ", offset)
	nthtriangle := []float32{
		offset, - width/2.0, 0,
		offset + width, -width/2.0, 0,
		offset + width/2.0, width/2.0, 0,
	}
	// fmt.Printf("%v ", nthtriangle)
	return nthtriangle
}

func RotationMatrix(x float32, y float32, z float32) glm.Mat4 {
	a := glm.Ident4()
	a = a.Mul4(glm.Rotate3DX(Rad(x)).Mat4())
	a = a.Mul4(glm.Rotate3DY(Rad(y)).Mat4())
	a = a.Mul4(glm.Rotate3DZ(Rad(z)).Mat4())
	return a
}

func Rad(a float32) (float32) {
	return float32(math.Pi) * a / 180
}

func processInput(window *glfw.Window, deltatime float32) {
	distance := movementspeed * deltatime
	if keys[glfw.KeyW] {
		movementptr := Camera.LookVector.Clone().Normalise().Scale(distance)
		Camera.Position = Camera.Position.Add(*movementptr)
	}
	if keys[glfw.KeyS] {
		movementptr := Camera.LookVector.Clone().Normalise().Scale(-distance)
		Camera.Position = Camera.Position.Add(*movementptr)
	}
	if keys[glfw.KeyA] {
		movementptr := Camera.RightVector.Clone().Normalise().Scale(-distance)
		Camera.Position = Camera.Position.Add(*movementptr)
	}
	if keys[glfw.KeyD] {
		movementptr := Camera.RightVector.Clone().Normalise().Scale(distance)
		Camera.Position = Camera.Position.Add(*movementptr)
	}
	if keys[glfw.KeySpace] {
		movementptr := Camera.UpVector.Clone().Normalise().Scale(distance)
		Camera.Position = Camera.Position.Add(*movementptr)
	}
	if keys[glfw.KeyLeftControl] {
		movementptr := Camera.UpVector.Clone().Normalise().Scale(-distance)
		Camera.Position = Camera.Position.Add(*movementptr)
	}
}

func keyCallback(window *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
	if (key == glfw.KeyEscape && action == glfw.Press) {
		window.SetShouldClose(true)
	}

	// update trackpad of keys
	if action == glfw.Press {
		keys[key] = true
	} else if action == glfw.Release {
		keys[key] = false
	}
}

func mouseCallback(window *glfw.Window, xpos float64, ypos float64) {
	delx := xpos - lastmousex
	dely := ypos - lastmousey
	lastmousex = xpos
	lastmousey = ypos
	

	fmt.Printf(":: delx %v, dely %v ::", delx, dely)

	Camera.RotateCamPitch(-float32(delx) * sensitivity)
	Camera.RotateCamYaw(-float32(dely) * sensitivity)
}

func mouseButtonCallback(window *glfw.Window, button glfw.MouseButton, action glfw.Action, mods glfw.ModifierKey) {

}

func framebuffer_size_callback(window *glfw.Window, width int, height int) {
	gl.Viewport(0, 0, int32(width), int32(height))

	projMatrix = glm.Perspective(Rad(CAMFOV), w/h, .1, 100)
}
