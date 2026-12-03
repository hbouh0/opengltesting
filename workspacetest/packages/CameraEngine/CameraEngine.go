package CameraEngine 

import (
	"VectorsModule"
	"MatricesModule"
	glm "github.com/go-gl/mathgl/mgl32"
	"math"
)

type Vector3 = Vectors.Vector3

type Camera struct {
	Position Vector3;

	Orientation Vectors.Angles;

	LookVector Vector3
	RightVector Vector3
	UpVector Vector3
}

var (
	Array = Vectors.Array
)


func CreateCamera(pos [3]float32, ang [2]float32) (*Camera) {
	var cam Camera
	if pos != [3]float32{0,0,0} {
		cam.Position.SetVectorAttribute(pos)
	}
	if ang != [2]float32{0,0} {
		
	}
	cam.LookVector.SetVectorAttribute([3]float32{0,0,-1})
	cam.RightVector.SetVectorAttribute([3]float32{1,0,0})
	cam.UpVector.SetVectorAttribute([3]float32{0, 1, 0})
	return &cam
}



func (cam *Camera) PosArray() [3]float32 {
	pos := [3]float32{0,0,0}
	pos[0] = cam.Position.X
	pos[1] = cam.Position.Y
	pos[2] = cam.Position.Z
	return pos
}

func CamMatrix4(cam Camera) Matrices.Matrix4X4 {
	return Matrices.Matrix4X4{
		Ihat: Vectors.Vec3_4(cam.LookVector, false),
		Jhat: Vectors.Vec3_4(cam.RightVector, false),
		Khat: Vectors.Vec3_4(cam.UpVector, false),
		Dhat: Vectors.Vector4{X: 0, Y: 0, Z: 0, W: 1},
	}
}

func (cam *Camera) RotateCamPitch(ang float32)  {
	camval := *cam
	cammatrix := Matrices.RotationMatrixY(ang).MulMatrix4(CamMatrix4(camval))
	cam.LookVector = Vectors.Vec4_3(cammatrix.Ihat)
	cam.RightVector = Vectors.Vec4_3(cammatrix.Jhat)
	cam.UpVector = Vectors.Vec4_3(cammatrix.Khat)
	// newlookvec := (Matrices.RotationMatrixY(ang)).Mul4(Vectors.Vec3_4(cam.LookVector, true))
	// newrightvec := (Matrices.RotationMatrixY(ang)).Mul4(Vectors.Vec3_4(cam.RightVector, true))
	// cam.LookVector = Vectors.Vec4_3(newlookvec)
	// cam.RightVector = Vectors.Vec4_3(newrightvec)
}

func (cam *Camera) RotateCamYaw(ang float32)  {
	// camval := *cam
	// cammatrix := Matrices.RotationMatrixX(ang).MulMatrix4(CamMatrix4(camval))
	// cam.LookVector = Vectors.Vec4_3(cammatrix.Ihat)
	// cam.RightVector = Vectors.Vec4_3(cammatrix.Jhat)
	// cam.UpVector = Vectors.Vec4_3(cammatrix.Khat)
	axis := glm.Vec3{cam.RightVector.X, cam.RightVector.Y, cam.RightVector.Z}
	glmlookvec := glm.Vec4{cam.LookVector.X, cam.LookVector.Y, cam.LookVector.Z, 1}
	lookvec := glm.HomogRotate3D(ang, axis).Mul4x1(glmlookvec)
	// rightvec := glm.Vec4(cam.RightVector.X, cam.RightVector.Y, cam.RightVector.Z, cam.RightVector.W)
	// rightvec = glm.HomogRotate(ang, axis).Mul4(rightvec)
	glmupvec := glm.Vec4{cam.UpVector.X, cam.UpVector.Y, cam.UpVector.Z, 1}
	upvec := glm.HomogRotate3D(ang, axis).Mul4x1(glmupvec)

	lookvecarray := [3]float32{lookvec[0], lookvec[1], lookvec[2]}
	upvecarray := [3]float32{upvec[0], upvec[1], upvec[2]}

	if planeAngle(Vectors.Vec3(upvecarray)) < 0 {
		return
	}

	cam.LookVector = Vectors.Vec3(lookvecarray)
	cam.UpVector = Vectors.Vec3(upvecarray)	
	
	// newlookvec := (Matrices.RotationMatrixX(ang)).Mul4(Vectors.Vec3_4(cam.LookVector, true))
	// newupvec := (Matrices.RotationMatrixX(ang)).Mul4(Vectors.Vec3_4(cam.UpVector, true))
	// cam.LookVector = Vectors.Vec4_3(newlookvec)
	// cam.UpVector = Vectors.Vec4_3(newupvec)
}

func planeAngle(v Vector3) float32 {
	planardist := math.Sqrt(float64(v.X * v.X + v.Z * v.Z))
	angle := math.Atan(float64(v.Y)/planardist)
	return float32(angle)
}