import '@testing-library/jest-dom'

// Mock for lightweight-charts (requires matchMedia)
Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => true,
  }),
})

// Mock for HTMLCanvasElement.getContext (required by lightweight-charts)
HTMLCanvasElement.prototype.getContext = function() {
  return null
}
HTMLCanvasElement.prototype.addEventListener = function() {}
HTMLCanvasElement.prototype.removeEventListener = function() {}