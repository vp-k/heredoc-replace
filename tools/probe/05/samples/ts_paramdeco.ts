function Inject(t: string) { return (a: any, b: any, c: number) => {}; }
export class S {
  constructor(@Inject("x") private x: string) {}
}
