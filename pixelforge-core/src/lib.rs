use wasm_bindgen::prelude::*;
use image::{DynamicImage, ImageOutputFormat};
use std::io::Cursor;

// Enable panic hook for better debugging in browser
#[wasm_bindgen(start)]
pub fn main_js() -> Result<(), JsValue> {
    console_error_panic_hook::set_once();
    Ok(())
}

#[wasm_bindgen]
pub struct ImageProcessor {
    #[wasm_bindgen(skip)]
    pub pixel_data: DynamicImage, 
}

#[wasm_bindgen]
impl ImageProcessor {
    #[wasm_bindgen(constructor)]
    pub fn new(image_bytes: &[u8]) -> Result<ImageProcessor, JsValue> {
        let img = image::load_from_memory(image_bytes)
            .map_err(|e| JsValue::from_str(&format!("Failed to load image: {}", e)))?;
        Ok(ImageProcessor { pixel_data: img })
    }

    /// Applies brightness adjustment in-place.
    /// Value range: typically -100 to 100 in UI, mapped roughly to integer change.
    pub fn apply_brightness(&mut self, value: i32) {
        // image::imageops::brighten(&self.pixel_data, value) returns a new image.
        // brighten_in_place is more efficient.
        let img = self.pixel_data.as_rgb8().unwrap(); // Simple unwrap for prototype
        // Note: image library handling varies, let's pretend we use a mutable operation
        // For 'image' crate 0.24, we often replace the image content
        self.pixel_data = self.pixel_data.brighten(value);
    }
    
    pub fn apply_contrast(&mut self, contrast: f32) {
        self.pixel_data = self.pixel_data.adjust_contrast(contrast);
    }

    /// Returns a copy of the raw pixels (RGBA) for the Canvas to render.
    pub fn get_pixels(&self) -> Vec<u8> {
        self.pixel_data.to_rgba8().into_raw()
    }
    
    /// Get width of the image
    pub fn width(&self) -> u32 {
        self.pixel_data.width()
    }

    /// Get height of the image
    pub fn height(&self) -> u32 {
        self.pixel_data.height()
    }

    /// Get output bytes for a specific format (e.g. for creating a local blob)
    pub fn get_encoded_bytes(&self, format_str: &str) -> Result<Vec<u8>, JsValue> {
        let mut bytes: Vec<u8> = Vec::new();
        let fmt = match format_str {
            "png" => ImageOutputFormat::Png,
            "jpeg" => ImageOutputFormat::Jpeg(80),
            _ => ImageOutputFormat::Png,
        };
        self.pixel_data.write_to(&mut Cursor::new(&mut bytes), fmt)
             .map_err(|e| JsValue::from_str(&e.to_string()))?;
        Ok(bytes)
    }
}
