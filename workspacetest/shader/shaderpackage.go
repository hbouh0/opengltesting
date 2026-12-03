package shader

import (
	"fmt"
	"os"
	"log"
	
	"github.com/go-gl/gl/v4.1-core/gl"
	glm "github.com/go-gl/mathgl/mgl32"
)

type Shader struct {
	ID uint32
	
	// Shader()
}




func NewShader(vertexPath string, fragmentPath string) (*Shader) {
	vertexShaderSource, verr := os.ReadFile(vertexPath) // For vert shader read access.
	if verr != nil {
		log.Fatal(verr)
	} else {
		fmt.Printf(" successfully read file vertex ")
	}
	
	vertexShader := gl.CreateShader(gl.VERTEX_SHADER)
	cVertSources, freeVert := gl.Strs(string(vertexShaderSource) + "\x00")
	gl.ShaderSource(vertexShader, 1, cVertSources, nil)
	freeVert()
	gl.CompileShader(vertexShader)

	fragmentShaderSource, ferr := os.ReadFile(fragmentPath) // For frag shader read access.
	if ferr != nil {
		log.Fatal(ferr)
	} else {
		fmt.Printf(" successfully read file fragment ")
	}	
	fragmentShader := gl.CreateShader(gl.FRAGMENT_SHADER)
	cFragSources, freeFrag := gl.Strs(string(fragmentShaderSource) + "\x00")
	gl.ShaderSource(fragmentShader, 1, cFragSources, nil)
	freeFrag()
	gl.CompileShader(fragmentShader)
	// Link Program
	shaderProgram := gl.CreateProgram() 
	gl.AttachShader(shaderProgram, vertexShader)
	gl.AttachShader(shaderProgram, fragmentShader)
	
	gl.LinkProgram(shaderProgram)
	// Clean up shaders after linking
	gl.DeleteShader(vertexShader)
	gl.DeleteShader(fragmentShader)
	var resultShader Shader
	resultShader.ID = shaderProgram

	

	return &resultShader
}


// memorise this format: func (receivervar *addresstype) functiontobeapplied (returnvar type) {} 

func (s *Shader) Use()  {
	gl.UseProgram(s.ID)
}

func (s *Shader) SetBool(name string, value bool) {
	var intVal int32 = 0
	if value {
		intVal = 1
	}
	gl.Uniform1i(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), intVal)
}


func (s *Shader) SetInt(name string, value int32) {
	gl.Uniform1i(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), value)
}


func (s *Shader) SetFloat(name string, value float32) {
	gl.Uniform1f(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), value)
}


func (s *Shader) SetVec2(name string, value glm.Vec2) {
	gl.Uniform2fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, &value[0])
}


func (s *Shader) SetVec2XY(name string, x, y float32) {
	gl.Uniform2f(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), x, y)
}


func (s *Shader) SetVec3(name string, value glm.Vec3) {
	gl.Uniform3fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, &value[0])
}


func (s *Shader) SetVec3XYZ(name string, x, y, z float32) {
	gl.Uniform3f(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), x, y, z)
}


func (s *Shader) SetVec4(name string, value glm.Vec4) {
	gl.Uniform4fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, &value[0])
}


func (s *Shader) SetVec4XYZW(name string, x, y, z, w float32) {
	gl.Uniform4f(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), x, y, z, w)
}


func (s *Shader) SetMat2(name string, mat glm.Mat2) {
	gl.UniformMatrix2fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, false, &mat[0])
}


func (s *Shader) SetMat3(name string, mat glm.Mat3) {
	gl.UniformMatrix3fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, false, &mat[0])
}


func (s *Shader) SetMat4(name string, mat glm.Mat4) {
	gl.UniformMatrix4fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, false, &mat[0])
}

func (s *Shader) End() {
	gl.DeleteProgram(s.ID)
}


func PrintTestingShader(s string) {
	fmt.Printf("%v", s)
}

func glinitalize() {
	gl.Init()
}
