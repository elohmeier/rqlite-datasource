// Jest setup provided by Grafana scaffolding
import './.config/jest-setup';

// @grafana/ui Combobox measures option widths using a 2D canvas context
if (typeof HTMLCanvasElement !== 'undefined') {
  HTMLCanvasElement.prototype.getContext = jest.fn(() => ({
    measureText: (text: string) => ({ width: text.length * 8 }),
    font: '',
  })) as unknown as typeof HTMLCanvasElement.prototype.getContext;
}
