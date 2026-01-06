<script setup>
import { onMounted, onUnmounted, ref } from 'vue';

const canvasRef = ref(null);
let animationId = null;
let viruses = [];

// Ebola filovirus characteristics:
// - Tubular filament with consistent ~80nm diameter
// - Length varies: 800-1400nm typically
// - Curved shapes: straight, "6", "U", shepherd's crook
class Virus {
  constructor(canvas) {
    this.canvas = canvas;
    this.reset(true);
  }

  reset(initial = false) {
    const w = this.canvas.width;
    const h = this.canvas.height;

    // Position - spread across canvas
    this.x = Math.random() * w;
    this.y = initial ? Math.random() * h : -100;

    // Size and depth (z-layer simulation) - fewer tiny ones
    const depthRand = Math.random();
    this.depth = depthRand < 0.4
      ? 0.35 + Math.random() * 0.25  // 40% are mid-distance (0.35 - 0.6)
      : 0.6 + Math.random() * 0.4;   // 60% are closer (0.6 - 1.0)
    this.length = (80 + Math.random() * 60) * this.depth; // Scaled length
    this.thickness = (8 + Math.random() * 4) * this.depth; // Consistent tubular diameter

    // Shape parameters for bezier curve
    this.shapeType = Math.floor(Math.random() * 6); // 0: crook, 1: "6" shape, 2: snake, 3: loop, 4: question mark, 5: coil
    this.curvature = 0.45 + Math.random() * 0.35; // Higher base curvature - always noticeably curved
    this.flipX = Math.random() > 0.5 ? 1 : -1;
    this.flipY = Math.random() > 0.5 ? 1 : -1;

    // Rotation and movement - faster speeds
    this.rotation = Math.random() * Math.PI * 2;
    this.rotationSpeed = (Math.random() - 0.5) * 0.008;
    this.vx = (Math.random() - 0.5) * 0.8;
    this.vy = 0.4 + Math.random() * 0.6;

    // Z-axis movement (toward/away from camera)
    this.vz = (Math.random() - 0.5) * 0.004; // Slow depth change
    this.minDepth = 0.1;
    this.maxDepth = 1.0;

    // Subtle oscillation for organic movement
    this.oscillationPhase = Math.random() * Math.PI * 2;
    this.oscillationSpeed = 0.01 + Math.random() * 0.02;
    this.oscillationAmount = 1 + Math.random() * 2;

    // Per-instance shape variation for uniqueness - subtle range to preserve curves
    this.curveVar1 = 0.9 + Math.random() * 0.2; // 0.9 - 1.1 (subtle)
    this.curveVar2 = 0.9 + Math.random() * 0.2;
    this.curveVar3 = 0.9 + Math.random() * 0.2;
    this.lengthStretch = 0.85 + Math.random() * 0.3; // 0.85 - 1.15

    // Base opacity will be calculated dynamically based on depth
    this.baseOpacity = 0.12 + Math.random() * 0.08;
  }

  generatePath(ctx) {
    const len = this.length * this.lengthStretch;
    const c = this.curvature * len;
    const fy = this.flipY;
    const v1 = this.curveVar1;
    const v2 = this.curveVar2;
    const v3 = this.curveVar3;

    ctx.beginPath();

    switch (this.shapeType) {
      case 0: // Shepherd's crook - classic Ebola
        ctx.moveTo(0, 0);
        ctx.bezierCurveTo(
          len * 0.15 * v1, c * 0.4 * v2 * fy,
          len * 0.35 * v2, c * 0.7 * v1 * fy,
          len * 0.55 * v3, c * 0.95 * v2 * fy
        );
        ctx.bezierCurveTo(
          len * 0.7 * v1, c * 1.15 * v3 * fy,
          len * 0.85 * v2, c * 1.2 * v1 * fy,
          len * 0.9 * v3, c * 1.0 * v2 * fy
        );
        ctx.bezierCurveTo(
          len * 0.92 * v1, c * 0.8 * v2 * fy,
          len * 0.85 * v2, c * 0.65 * v3 * fy,
          len * 0.75 * v3, c * 0.7 * v1 * fy
        );
        break;

      case 1: // Curled end - "6" shape
        ctx.moveTo(0, 0);
        ctx.bezierCurveTo(
          len * 0.2 * v1, c * 0.5 * v2 * fy,
          len * 0.45 * v2, c * 0.9 * v3 * fy,
          len * 0.6 * v3, c * 1.1 * v1 * fy
        );
        ctx.bezierCurveTo(
          len * 0.72 * v2, c * 1.25 * v1 * fy,
          len * 0.78 * v1, c * 1.2 * v2 * fy,
          len * 0.75 * v3, c * 1.0 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.7 * v1, c * 0.85 * v2 * fy,
          len * 0.6 * v2, c * 0.8 * v1 * fy,
          len * 0.55 * v3, c * 0.9 * v3 * fy
        );
        break;

      case 2: // Organic S-bend
        ctx.moveTo(0, 0);
        ctx.bezierCurveTo(
          len * 0.12 * v1, c * 0.55 * v2 * fy,
          len * 0.28 * v2, c * 0.9 * v1 * fy,
          len * 0.45 * v3, c * 0.75 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.58 * v2, c * 0.5 * v1 * fy,
          len * 0.72 * v1, c * 0.15 * v2 * fy,
          len * 0.85 * v3, -c * 0.1 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.92 * v1, -c * 0.25 * v2 * fy,
          len * 0.98 * v2, -c * 0.15 * v1 * fy,
          len * v3, c * 0.05 * v3 * fy
        );
        break;

      case 3: // Undulating worm
        ctx.moveTo(0, 0);
        ctx.bezierCurveTo(
          len * 0.1 * v1, c * 0.6 * v2 * fy,
          len * 0.22 * v2, c * 0.95 * v3 * fy,
          len * 0.38 * v3, c * 0.8 * v1 * fy
        );
        ctx.bezierCurveTo(
          len * 0.5 * v2, c * 0.55 * v1 * fy,
          len * 0.62 * v1, c * 0.35 * v2 * fy,
          len * 0.75 * v3, c * 0.5 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.85 * v1, c * 0.65 * v2 * fy,
          len * 0.95 * v2, c * 0.55 * v1 * fy,
          len * v3, c * 0.7 * v3 * fy
        );
        break;

      case 4: // Sweeping arc with bend
        ctx.moveTo(0, 0);
        ctx.bezierCurveTo(
          len * 0.18 * v1, c * 0.45 * v2 * fy,
          len * 0.4 * v2, c * 0.85 * v1 * fy,
          len * 0.6 * v3, c * 1.0 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.75 * v2, c * 1.1 * v1 * fy,
          len * 0.88 * v1, c * 0.95 * v2 * fy,
          len * 0.95 * v3, c * 0.7 * v3 * fy
        );
        break;

      case 5: // Hooked filament
        ctx.moveTo(0, 0);
        ctx.bezierCurveTo(
          len * 0.2 * v1, c * 0.35 * v2 * fy,
          len * 0.42 * v2, c * 0.7 * v1 * fy,
          len * 0.62 * v3, c * 0.9 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.78 * v2, c * 1.05 * v1 * fy,
          len * 0.9 * v1, c * 1.1 * v2 * fy,
          len * 0.95 * v3, c * 0.95 * v3 * fy
        );
        ctx.bezierCurveTo(
          len * 0.98 * v1, c * 0.8 * v2 * fy,
          len * 0.94 * v2, c * 0.65 * v1 * fy,
          len * 0.88 * v3, c * 0.72 * v3 * fy
        );
        break;
    }
  }

  update() {
    // Oscillating horizontal movement
    this.oscillationPhase += this.oscillationSpeed;
    const oscillation = Math.sin(this.oscillationPhase) * this.oscillationAmount;

    this.x += this.vx + oscillation * 0.1;
    this.y += this.vy * this.depth; // Deeper = faster (parallax)
    this.rotation += this.rotationSpeed;

    // Z-axis movement (depth change)
    this.depth += this.vz;
    if (this.depth <= this.minDepth || this.depth >= this.maxDepth) {
      this.vz *= -1; // Reverse direction
      this.depth = Math.max(this.minDepth, Math.min(this.maxDepth, this.depth));
    }

    // Reset when off screen
    if (this.y > this.canvas.height + 150 ||
        this.x < -150 ||
        this.x > this.canvas.width + 150) {
      this.reset();
    }
  }

  // Get current scale based on depth
  getScale() {
    return this.depth;
  }

  // Get current opacity based on depth
  getOpacity() {
    return this.baseOpacity + this.depth * 0.15;
  }

  // Evaluate a cubic bezier curve at parameter t
  bezierPoint(p0, p1, p2, p3, t) {
    const mt = 1 - t;
    const mt2 = mt * mt;
    const mt3 = mt2 * mt;
    const t2 = t * t;
    const t3 = t2 * t;

    return {
      x: mt3 * p0.x + 3 * mt2 * t * p1.x + 3 * mt * t2 * p2.x + t3 * p3.x,
      y: mt3 * p0.y + 3 * mt2 * t * p1.y + 3 * mt * t2 * p2.y + t3 * p3.y
    };
  }

  // Get the bezier curve control points for this virus shape
  getBezierCurves() {
    const len = this.length * this.lengthStretch;
    const c = this.curvature * len;
    const fy = this.flipY;
    const v1 = this.curveVar1;
    const v2 = this.curveVar2;
    const v3 = this.curveVar3;

    const curves = [];

    switch (this.shapeType) {
      case 0: // Shepherd's crook
        curves.push({
          p0: { x: 0, y: 0 },
          p1: { x: len * 0.15 * v1, y: c * 0.4 * v2 * fy },
          p2: { x: len * 0.35 * v2, y: c * 0.7 * v1 * fy },
          p3: { x: len * 0.55 * v3, y: c * 0.95 * v2 * fy }
        });
        curves.push({
          p0: { x: len * 0.55 * v3, y: c * 0.95 * v2 * fy },
          p1: { x: len * 0.7 * v1, y: c * 1.15 * v3 * fy },
          p2: { x: len * 0.85 * v2, y: c * 1.2 * v1 * fy },
          p3: { x: len * 0.9 * v3, y: c * 1.0 * v2 * fy }
        });
        curves.push({
          p0: { x: len * 0.9 * v3, y: c * 1.0 * v2 * fy },
          p1: { x: len * 0.92 * v1, y: c * 0.8 * v2 * fy },
          p2: { x: len * 0.85 * v2, y: c * 0.65 * v3 * fy },
          p3: { x: len * 0.75 * v3, y: c * 0.7 * v1 * fy }
        });
        break;

      case 1: // Curled end - "6" shape
        curves.push({
          p0: { x: 0, y: 0 },
          p1: { x: len * 0.2 * v1, y: c * 0.5 * v2 * fy },
          p2: { x: len * 0.45 * v2, y: c * 0.9 * v3 * fy },
          p3: { x: len * 0.6 * v3, y: c * 1.1 * v1 * fy }
        });
        curves.push({
          p0: { x: len * 0.6 * v3, y: c * 1.1 * v1 * fy },
          p1: { x: len * 0.72 * v2, y: c * 1.25 * v1 * fy },
          p2: { x: len * 0.78 * v1, y: c * 1.2 * v2 * fy },
          p3: { x: len * 0.75 * v3, y: c * 1.0 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.75 * v3, y: c * 1.0 * v3 * fy },
          p1: { x: len * 0.7 * v1, y: c * 0.85 * v2 * fy },
          p2: { x: len * 0.6 * v2, y: c * 0.8 * v1 * fy },
          p3: { x: len * 0.55 * v3, y: c * 0.9 * v3 * fy }
        });
        break;

      case 2: // Organic S-bend
        curves.push({
          p0: { x: 0, y: 0 },
          p1: { x: len * 0.12 * v1, y: c * 0.55 * v2 * fy },
          p2: { x: len * 0.28 * v2, y: c * 0.9 * v1 * fy },
          p3: { x: len * 0.45 * v3, y: c * 0.75 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.45 * v3, y: c * 0.75 * v3 * fy },
          p1: { x: len * 0.58 * v2, y: c * 0.5 * v1 * fy },
          p2: { x: len * 0.72 * v1, y: c * 0.15 * v2 * fy },
          p3: { x: len * 0.85 * v3, y: -c * 0.1 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.85 * v3, y: -c * 0.1 * v3 * fy },
          p1: { x: len * 0.92 * v1, y: -c * 0.25 * v2 * fy },
          p2: { x: len * 0.98 * v2, y: -c * 0.15 * v1 * fy },
          p3: { x: len * v3, y: c * 0.05 * v3 * fy }
        });
        break;

      case 3: // Undulating worm
        curves.push({
          p0: { x: 0, y: 0 },
          p1: { x: len * 0.1 * v1, y: c * 0.6 * v2 * fy },
          p2: { x: len * 0.22 * v2, y: c * 0.95 * v3 * fy },
          p3: { x: len * 0.38 * v3, y: c * 0.8 * v1 * fy }
        });
        curves.push({
          p0: { x: len * 0.38 * v3, y: c * 0.8 * v1 * fy },
          p1: { x: len * 0.5 * v2, y: c * 0.55 * v1 * fy },
          p2: { x: len * 0.62 * v1, y: c * 0.35 * v2 * fy },
          p3: { x: len * 0.75 * v3, y: c * 0.5 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.75 * v3, y: c * 0.5 * v3 * fy },
          p1: { x: len * 0.85 * v1, y: c * 0.65 * v2 * fy },
          p2: { x: len * 0.95 * v2, y: c * 0.55 * v1 * fy },
          p3: { x: len * v3, y: c * 0.7 * v3 * fy }
        });
        break;

      case 4: // Sweeping arc with bend
        curves.push({
          p0: { x: 0, y: 0 },
          p1: { x: len * 0.18 * v1, y: c * 0.45 * v2 * fy },
          p2: { x: len * 0.4 * v2, y: c * 0.85 * v1 * fy },
          p3: { x: len * 0.6 * v3, y: c * 1.0 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.6 * v3, y: c * 1.0 * v3 * fy },
          p1: { x: len * 0.75 * v2, y: c * 1.1 * v1 * fy },
          p2: { x: len * 0.88 * v1, y: c * 0.95 * v2 * fy },
          p3: { x: len * 0.95 * v3, y: c * 0.7 * v3 * fy }
        });
        break;

      case 5: // Hooked filament
        curves.push({
          p0: { x: 0, y: 0 },
          p1: { x: len * 0.2 * v1, y: c * 0.35 * v2 * fy },
          p2: { x: len * 0.42 * v2, y: c * 0.7 * v1 * fy },
          p3: { x: len * 0.62 * v3, y: c * 0.9 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.62 * v3, y: c * 0.9 * v3 * fy },
          p1: { x: len * 0.78 * v2, y: c * 1.05 * v1 * fy },
          p2: { x: len * 0.9 * v1, y: c * 1.1 * v2 * fy },
          p3: { x: len * 0.95 * v3, y: c * 0.95 * v3 * fy }
        });
        curves.push({
          p0: { x: len * 0.95 * v3, y: c * 0.95 * v3 * fy },
          p1: { x: len * 0.98 * v1, y: c * 0.8 * v2 * fy },
          p2: { x: len * 0.94 * v2, y: c * 0.65 * v1 * fy },
          p3: { x: len * 0.88 * v3, y: c * 0.72 * v3 * fy }
        });
        break;
    }

    return curves;
  }

  // Get points along the actual bezier path for placing knobs
  getPathPoints(numPoints) {
    const curves = this.getBezierCurves();
    const points = [];
    const pointsPerCurve = Math.ceil(numPoints / curves.length);

    for (const curve of curves) {
      for (let i = 1; i <= pointsPerCurve; i++) {
        const t = i / (pointsPerCurve + 1);
        const pt = this.bezierPoint(curve.p0, curve.p1, curve.p2, curve.p3, t);
        points.push(pt);
      }
    }

    return points;
  }

  draw(ctx) {
    const scale = this.getScale();
    const opacity = this.getOpacity();

    ctx.save();
    ctx.translate(this.x, this.y);
    ctx.rotate(this.rotation);
    ctx.scale(scale, scale);

    // Draw multiple layers for 3D tubular effect
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';

    // Shadow/ambient layer
    ctx.strokeStyle = `rgba(60, 10, 10, ${opacity * 0.4})`;
    ctx.lineWidth = this.thickness * 1.8;
    ctx.filter = `blur(${2 + 3 * scale}px)`;
    this.generatePath(ctx);
    ctx.stroke();

    // Reset filter for sharp layers
    ctx.filter = 'none';

    // Base layer (dark red shadow)
    ctx.strokeStyle = `rgba(80, 15, 15, ${opacity})`;
    ctx.lineWidth = this.thickness * 1.2;
    this.generatePath(ctx);
    ctx.stroke();

    // Main body (red gradient for 3D tube)
    const gradient = ctx.createLinearGradient(0, -this.thickness, 0, this.thickness);
    gradient.addColorStop(0, `rgba(200, 55, 50, ${opacity})`);
    gradient.addColorStop(0.3, `rgba(160, 40, 38, ${opacity})`);
    gradient.addColorStop(0.5, `rgba(130, 30, 28, ${opacity})`);
    gradient.addColorStop(1, `rgba(90, 20, 18, ${opacity})`);

    ctx.strokeStyle = gradient;
    ctx.lineWidth = this.thickness;
    this.generatePath(ctx);
    ctx.stroke();

    // Top highlight (bright red/orange)
    ctx.strokeStyle = `rgba(240, 90, 70, ${opacity * 0.5})`;
    ctx.lineWidth = this.thickness * 0.25;
    this.generatePath(ctx);
    ctx.stroke();

    // Draw white glycoprotein knobs along the path
    const knobPoints = this.getPathPoints(8 + Math.floor(this.length / 15));
    const knobSize = this.thickness * 0.35;

    for (let i = 0; i < knobPoints.length; i++) {
      const pt = knobPoints[i];
      // Offset knobs to sides of the filament
      const side = (i % 2 === 0) ? 1 : -1;
      const offsetY = side * this.thickness * 0.4;

      // Teal/cyan knob with gradient (matches hotzone-teal #4ECDC4)
      const knobGrad = ctx.createRadialGradient(
        pt.x, pt.y + offsetY, 0,
        pt.x, pt.y + offsetY, knobSize
      );
      knobGrad.addColorStop(0, `rgba(120, 230, 220, ${opacity * 0.95})`);
      knobGrad.addColorStop(0.5, `rgba(78, 205, 196, ${opacity * 0.85})`);
      knobGrad.addColorStop(1, `rgba(50, 160, 150, ${opacity * 0.7})`);

      ctx.beginPath();
      ctx.arc(pt.x, pt.y + offsetY, knobSize, 0, Math.PI * 2);
      ctx.fillStyle = knobGrad;
      ctx.fill();
    }

    ctx.restore();
  }
}

const initCanvas = () => {
  const canvas = canvasRef.value;
  if (!canvas) return;

  const resize = () => {
    canvas.width = window.innerWidth;
    canvas.height = window.innerHeight;
  };

  resize();
  window.addEventListener('resize', resize);

  // Create viruses - moderate count
  const count = Math.floor((canvas.width * canvas.height) / 30000);
  viruses = [];
  for (let i = 0; i < Math.max(35, Math.min(count, 70)); i++) {
    viruses.push(new Virus(canvas));
  }

  // Sort by depth for proper layering
  viruses.sort((a, b) => a.depth - b.depth);

  const ctx = canvas.getContext('2d');

  const animate = () => {
    ctx.clearRect(0, 0, canvas.width, canvas.height);

    for (const virus of viruses) {
      virus.update();
      virus.draw(ctx);
    }

    animationId = requestAnimationFrame(animate);
  };

  animate();
};

onMounted(() => {
  initCanvas();
});

onUnmounted(() => {
  if (animationId) {
    cancelAnimationFrame(animationId);
  }
  window.removeEventListener('resize', () => {});
});
</script>

<template>
  <canvas
    ref="canvasRef"
    class="fixed inset-0 pointer-events-none z-0"
  />
</template>
