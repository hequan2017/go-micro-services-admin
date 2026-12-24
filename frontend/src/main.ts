import { createApp } from 'vue'
import { createPinia } from 'pinia'

// Element Plus 的暗色主题变量。组件自身的样式由 unplugin 按需引入，不需要整体引入样式包
import 'element-plus/theme-chalk/dark/css-vars.css'
import '@/styles/index.css'

import App from './App.vue'
import router from './router'
import { permissionDirective } from './directives/permission'

const app = createApp(App)

// v-perm：没有权限码时把元素从页面上移除
app.directive('perm', permissionDirective)

app.use(createPinia())
app.use(router)

app.mount('#app')
