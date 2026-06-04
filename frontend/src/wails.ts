type AnyFn = (...args: any[]) => Promise<any>;

const app = (window as any).go?.backend?.App ?? {};

export const api = new Proxy(app, {
  get(target, prop: string) {
    const fn = target[prop] as AnyFn | undefined;
    if (!fn) {
      return async () => {
        throw new Error(`Metodo Wails nao disponivel: ${prop}`);
      };
    }
    return fn.bind(target);
  },
}) as Record<string, AnyFn>;
