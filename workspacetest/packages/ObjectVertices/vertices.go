package ObjectVertices

import (
	
)

// 6 cubes in 3d space, implement rendering from file vertex data later

var Cube = []float32{
	-0.5, -0.5, -0.5,  
	0.5, -0.5, -0.5,	
	0.5,  0.5, -0.5,	
	0.5,  0.5, -0.5,	
	-0.5,  0.5, -0.5,	
	-0.5, -0.5, -0.5,	

	-0.5, -0.5,  0.5,	
	0.5, -0.5,  0.5,	
	0.5,  0.5,  0.5,	
	0.5,  0.5,  0.5,	
	-0.5,  0.5,  0.5,
	-0.5, -0.5,  0.5,

	-0.5,  0.5,  0.5,
	-0.5,  0.5, -0.5,
	-0.5, -0.5, -0.5,
	-0.5, -0.5, -0.5,
	-0.5, -0.5,  0.5,
	-0.5,  0.5,  0.5,

	0.5,  0.5,  0.5,
	0.5,  0.5, -0.5,
	0.5, -0.5, -0.5,
	0.5, -0.5, -0.5,
	0.5, -0.5,  0.5,
	0.5,  0.5,  0.5,

	-0.5, -0.5, -0.5,
	0.5, -0.5, -0.5,
	0.5, -0.5,  0.5,
	0.5, -0.5,  0.5,
	-0.5, -0.5,  0.5,
	-0.5, -0.5, -0.5,

	-0.5,  0.5, -0.5,
	0.5,  0.5, -0.5,
	0.5,  0.5,  0.5,
	0.5,  0.5,  0.5,
	-0.5,  0.5,  0.5,
	-0.5,  0.5, -0.5,
	

}

func SetCubeColour(vert []float32, col map[int][]float32) []float32 {
	
	expectedSize := len(vert) * 2
	data := make([]float32, 0, expectedSize)

	
	for i := 0; i < len(vert)/9; i++ {
		
		colour, exists := col[i]
		if !exists {
			colour = []float32{1.0, 1.0, 1.0} 
		}

		
		for index := 0; index < 3; index++ {
			
			vertStart := (i * 9) + (index * 3)

			
			data = append(data, vert[vertStart], vert[vertStart+1], vert[vertStart+2])
			
			
			data = append(data, colour...)
		}
	}

	return data
}