import { useFrame } from '@react-three/fiber';
import { useMemo, useRef } from 'react';
import * as THREE from 'three';

export function StarField() {
  const pointsRef = useRef<THREE.Points>(null);

  const [positions] = useMemo(() => {
    const count = 2000;
    const pos = new Float32Array(count * 3);
    for (let i = 0; i < count * 3; i++) {
        pos[i] = (Math.random() - 0.5) * 4000; 
    }
    return [pos];
  }, []);

  // Simple cirular texture
  const dotTexture = useMemo(() => {
    const canvas = document.createElement('canvas');
    canvas.width = 32;
    canvas.height = 32;
    const context = canvas.getContext('2d');
    if (context) {
      context.beginPath();
      context.arc(16, 16, 14, 0, Math.PI * 2, false);
      context.fillStyle = 'white';
      context.fill();
    }
    const tex = new THREE.CanvasTexture(canvas);
    return tex;
  }, []);

  useFrame(() => {
    if (pointsRef.current) {
        // Move points toward the camera locally by moving the entire object
        pointsRef.current.position.z += 0.8; // Actually moves camera conceptually
        
        // Loop back to give continuous field effect
        if (pointsRef.current.position.z > 2000) {
            pointsRef.current.position.z = 0;
        }
    }
  });

  return (
    <points ref={pointsRef}>
      <bufferGeometry>
        <bufferAttribute
          attach="attributes-position"
          count={positions.length / 3}
          array={positions}
          itemSize={3}
        />
      </bufferGeometry>
      <pointsMaterial
        size={1.5}
        sizeAttenuation={true}
        color={0xffffff}
        transparent={true}
        opacity={0.8}
        map={dotTexture}
        alphaTest={0.01}
      />
    </points>
  );
}
