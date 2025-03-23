/// <reference types="vite/client" />

// för attt typescript ska förstå .vue
declare module '*.vue' {
    import { DefineComponent } from 'vue'
    const component: DefineComponent<{}, {}, any>
    export default component
  }