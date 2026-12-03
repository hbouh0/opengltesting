package Vectors


import (
	"math"
)

type Vector2 struct {
	X float32;
	Y float32; 

}

type Vector3 struct {
	X float32;
	Y float32;
	Z float32;
}

type Vector4 struct {
	X float32;
	Y float32;
	Z float32;
	W float32;
}

// Remember it's float64 this will cause errors if you make function params float32 for angles
type Angles struct {
	Zenith float64;
	Azimuth float64;
}

func (v Vector3) Clone() *Vector3 {
	return &Vector3{X: v.X, Y: v.Y, Z: v.Z}
}

func (v *Vector3) SetVectorAttribute(pos [3]float32) {
	v.X = pos[0]
	v.Y = pos[1]
	v.Z = pos[2]
}

func Vec3(a [3]float32) Vector3 {
	var vec Vector3 
	vec.X = a[0]
	vec.Y = a[1]
	vec.Z = a[2]
	return vec
}

func Vec4(a [4]float32) Vector4 {
	var vec Vector4
	vec.X = a[0]
	vec.Y = a[1]
	vec.Z = a[2]
	vec.W = a[3]
	return vec
}

func Vec3_4(v1 Vector3, d bool) Vector4 {
	v2 := Vector4{
		X: v1.X,
		Y: v1.Y,
		Z: v1.Z,
		W: 0,
	}
	if d == true {
		v2.W = 1
	}

	return v2
}

func Vec4_3(v1 Vector4) Vector3 {
	v2 := Vector3{
		X: v1.X,
		Y: v1.Y,
		Z: v1.Z,
	}

	return v2
}

func  Array(v Vector3) [3]float32 {
	return [3]float32{v.X, v.Y, v.Z}
}

func (v Vector3) Add(other Vector3) Vector3 {
	return Vector3{
		X: v.X + other.X,
		Y: v.Y + other.Y,
		Z: v.Z + other.Z,
	}
}

func (v *Vector3) Scale(s float32) *Vector3 {
	v.X *= s
	v.Y *= s
	v.Z *= s
	return v
}

func (v Vector3) Dot(other Vector3) float32 {
	return (v.X * other.X) + (v.Y * other.Y) + (v.Z * other.Z)
}

func (v Vector3) Cross(other Vector3) Vector3 {
	return Vector3{
		X: v.Y*other.Z - v.Z*other.Y,
		Y: v.Z*other.X - v.X*other.Z,
		Z: v.X*other.Y - v.Y*other.X,
	}
}

func (v Vector3) Magnitude() float32 {
	return float32(math.Sqrt(float64((v.X * v.X) + (v.Y * v.Y) + (v.Z * v.Z))))
}

func (v *Vector3) Normalise() *Vector3 {
	mag := v.Magnitude()
	if mag > 0 {
		v.X /= mag
		v.Y /= mag
		v.Z /= mag
	}
	return v
}
