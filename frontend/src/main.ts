import { createApp } from 'vue'
import { createPinia } from 'pinia'
import Antd from 'ant-design-vue'
import App from './App.vue'
import router from './router'
import './styles/main.css'

const app = createApp(App)
app.use(createPinia())
app.use(router)
// 全量引入：个人站体积不敏感，按需引入的收益抵不上维护成本
app.use(Antd)
app.mount('#app')
