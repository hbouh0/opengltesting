package Matrices

import (
	"VectorsModule";
	"math"
)

type Vector2 = Vectors.Vector2
type Vector3 = Vectors.Vector3
type Vector4 = Vectors.Vector4

func cos(angle float32) float32{
	return float32(math.Cos(float64(angle)))
}

func sin(angle float32) float32{
	return float32(math.Sin(float64(angle)))
}


type Matrix2X2 struct {
	Ihat Vector2;
	Jhat Vector2;
}

type Matrix3X3 struct {
	Ihat Vector3;
	Jhat Vector3;
	Khat Vector3;
}

type Matrix4X4 struct {
	Ihat Vector4;
	Jhat Vector4;
	Khat Vector4;
	Dhat Vector4;
}

func Iden2() Matrix2X2 {
	return Matrix2X2{
		Ihat: Vector2{
			X: 1,
			Y: 0,
		},
		Jhat: Vector2{
			X: 0,
			Y: 1,
		},
	}
}

func Iden3() Matrix3X3 {
	return Matrix3X3{
		Ihat: Vector3{
			X: 1,
			Y: 0,
			Z: 0,
		},
		Jhat: Vector3{
			X: 0,
			Y: 1,
			Z: 0,
		},
		Khat: Vector3{
			X: 0,
			Y: 0,
			Z: 1,
		},
	}
}

func Iden4() Matrix4X4 {
	return Matrix4X4{
		Ihat: Vector4{
			X: 1,
			Y: 0,
			Z: 0,
			W: 0,
		},
		Jhat: Vector4{
			X: 0,
			Y: 1,
			Z: 0,
			W: 0,
		},
		Khat: Vector4{
			X: 0,
			Y: 0,
			Z: 1,
			W: 0,
		},
		Dhat: Vector4{
			X: 0,
			Y: 0,
			Z: 0,
			W: 1,
		},
	}
}

func (m Matrix2X2) Mul2(v1 Vector2) Vector2 {
	var v2 Vector2
	v2.X = v1.X * m.Ihat.X + v1.Y * m.Jhat.X
	v2.Y = v1.X * m.Ihat.Y + v1.Y * m.Jhat.Y
	return v2
}

func (m Matrix3X3) Mul3(v1 Vector3) Vector3 {
	var v2 Vector3
	v2.X = v1.X * m.Ihat.X + v1.Y * m.Jhat.X + v1.Z * m.Khat.X
	v2.Y = v1.X * m.Ihat.Y + v1.Y * m.Jhat.Y + v1.Z * m.Khat.Y
	v2.Z = v1.X * m.Ihat.Z + v1.Y * m.Jhat.Z + v1.Z * m.Khat.Z
	return v2
}

func (m Matrix4X4) Mul4(v1 Vector4) Vector4 {
	var v2 Vector4
	v2.X = v1.X * m.Ihat.X + v1.Y * m.Jhat.X + v1.Z * m.Khat.X + v1.W * m.Dhat.X
	v2.Y = v1.X * m.Ihat.Y + v1.Y * m.Jhat.Y + v1.Z * m.Khat.Y + v1.W * m.Dhat.Y
	v2.Z = v1.X * m.Ihat.Z + v1.Y * m.Jhat.Z + v1.Z * m.Khat.Z + v1.W * m.Dhat.Z
	v2.W = v1.X * m.Ihat.W + v1.Y * m.Jhat.W + v1.Z * m.Khat.W + v1.W * m.Dhat.W
	return v2
}

func (m1 Matrix4X4) MulMatrix4(m2 Matrix4X4) Matrix4X4 {
	var m3 Matrix4X4
	m3.Ihat = m1.Mul4(m2.Ihat)
	m3.Jhat = m1.Mul4(m2.Jhat)
	m3.Khat = m1.Mul4(m2.Khat)
	m3.Dhat = m1.Mul4(m2.Dhat)
	return m3
}

// add 3d and 2d later too lazy (i wont need 2d)
// solve gimbal lock later

func RotationMatrixX(a float32) Matrix4X4 {
	return Matrix4X4{
		Ihat: Vector4{
			X: 1,
			Y: 0,
			Z: 0,
			W: 0,
		},
		Jhat: Vector4{
			X: 0,
			Y: cos(a),
			Z: sin(a),
			W: 0,
		},
		Khat: Vector4{
			X: 0,
			Y: -sin(a),
			Z: cos(a),
			W: 0,
		},
		Dhat: Vector4{
			X: 0,
			Y: 0,
			Z: 0,
			W: 1,
		},
	}
}

func RotationMatrixY(a float32) Matrix4X4 {
	return Matrix4X4{
		Ihat: Vector4{
			X: cos(a),
			Y: 0,
			Z: -sin(a),
			W: 0,
		},
		Jhat: Vector4{
			X: 0,
			Y: 1,
			Z: 0,
			W: 0,
		},
		Khat: Vector4{
			X: sin(a),
			Y: 0,
			Z: cos(a),
			W: 0,
		},
		Dhat: Vector4{
			X: 0,
			Y: 0,
			Z: 0,
			W: 1,
		},
	}
}

// make sure you do the gimbal lock later 
func RotationMatrixZ(a float32) Matrix4X4 {
	return Matrix4X4{
		Ihat: Vector4{
			X: cos(a),
			Y: sin(a),
			Z: 0,
			W: 0,
		},
		Jhat: Vector4{
			X: -sin(a),
			Y: cos(a),
			Z: 0,
			W: 0,
		},
		Khat: Vector4{
			X: 0,
			Y: 0,
			Z: 1,
			W: 0,
		},
		Dhat: Vector4{
			X: 0,
			Y: 0,
			Z: 0,
			W: 1,
		},
	}
}

func TranslationMatrix(x float32, y float32, z float32) Matrix4X4 {
	return Matrix4X4{
		Ihat: Vector4{
			X: 1,
			Y: 0,
			Z: 0,
			W: 0,
		},
		Jhat: Vector4{
			X: 0,
			Y: 1,
			Z: 0,
			W: 0,
		},
		Khat: Vector4{
			X: 0,
			Y: 0,
			Z: 1,
			W: 0,
		},
		Dhat: Vector4{
			X: x,
			Y: y,
			Z: z,
			W: 1,
		},
	}
}
