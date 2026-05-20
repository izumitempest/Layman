import { useFrame } from '@react-three/fiber';
import { useRef } from 'react';
import * as THREE from 'three';

export function CompilerGlobe() {
  const meshRef = useRef<THREE.Mesh>(null);

  useFrame(() => {
    if (meshRef.current) {
      meshRef.current.rotation.y += 0.0008;
    }
  });

  return (
    <>
      <ambientLight intensity={0.5} />
      <pointLight position={[10, 10, 10]} intensity={1.5} color="#ffffff" />
      <mesh ref={meshRef}>
        <icosahedronGeometry args={[4, 3]} />
        <meshBasicMaterial 
          color="#C0392B" 
          wireframe={true} 
          transparent={true} 
          opacity={0.35} 
        />
      </mesh>
    </>
  );
}
