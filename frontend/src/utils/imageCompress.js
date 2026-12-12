/**
 * Compresses and resizes an uploaded image file on the client before uploading.
 * Keeps crisp Retina quality inside square product boxes (max 800x800px) while
 * keeping file size very lightweight (~40KB - 150KB WebP/JPEG).
 */
export async function compressProductImage(file, { maxDimension = 800, quality = 0.82 } = {}) {
  if (!file || !file.type.startsWith('image/')) {
    throw new Error('Vui lòng chọn tệp hình ảnh hợp lệ (JPG, PNG, WEBP)')
  }

  // Keep small animated GIFs untouched if under 600KB
  if (file.type === 'image/gif' && file.size <= 600 * 1024) {
    return file
  }

  const bitmap = await loadImage(file)
  let { width, height } = bitmap

  if (width > maxDimension || height > maxDimension) {
    const ratio = Math.min(maxDimension / width, maxDimension / height)
    width = Math.round(width * ratio)
    height = Math.round(height * ratio)
  }

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(bitmap, 0, 0, width, height)

  // Prefer WebP for best quality-to-size ratio, fallback to JPEG
  let blob = await canvasToBlob(canvas, 'image/webp', quality)
  let ext = 'webp'
  if (!blob || blob.type !== 'image/webp') {
    blob = await canvasToBlob(canvas, 'image/jpeg', quality)
    ext = 'jpg'
  }

  // If still > 450KB, compress slightly stronger
  if (blob.size > 450 * 1024) {
    blob = await canvasToBlob(canvas, blob.type, 0.7)
  }

  const baseName = file.name.replace(/\.[^.]+$/, '') || 'product'
  return new File([blob], `${baseName}.${ext}`, { type: blob.type })
}

function loadImage(file) {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      URL.revokeObjectURL(url)
      resolve(img)
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('Không thể đọc tệp ảnh'))
    }
    img.src = url
  })
}

function canvasToBlob(canvas, type, quality) {
  return new Promise((resolve) => {
    canvas.toBlob((b) => resolve(b), type, quality)
  })
}
