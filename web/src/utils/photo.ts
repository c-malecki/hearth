// Sending a photo from a camera or file: turned the right way up and shrunk in the browser first
// (phones take huge photos with the rotation only noted in the file), then uploaded.
import { request } from '@/api/client'
import type { Photo } from '@/api/types'

const MAX = 2048

export async function uploadPhoto(file: File): Promise<Photo> {
  let blob: Blob = file
  try {
    const bmp = await createImageBitmap(file, { imageOrientation: 'from-image' })
    const scale = Math.min(1, MAX / Math.max(bmp.width, bmp.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(bmp.width * scale)
    canvas.height = Math.round(bmp.height * scale)
    canvas.getContext('2d')!.drawImage(bmp, 0, 0, canvas.width, canvas.height)
    bmp.close()
    blob = await new Promise<Blob>((ok, fail) =>
      canvas.toBlob((b) => (b ? ok(b) : fail(new Error('no blob'))), 'image/jpeg', 0.85),
    )
  } catch {
    // An older browser: send the file as it is and let the server cope.
  }
  const form = new FormData()
  form.append('photo', blob, 'photo.jpg')
  return request<Photo>('POST', '/photos', form)
}
