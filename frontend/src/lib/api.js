import { Call } from '/wails/runtime.js';

export const api = (method, ...args) => Call.ByName(`main.App.${method}`, ...args);
