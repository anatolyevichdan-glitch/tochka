// Настройка Vite: React, Tailwind CSS и прокси API для локальной разработки.
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: { proxy: { '/api': {target:'http://127.0.0.1:8080',ws:true} } },
})
