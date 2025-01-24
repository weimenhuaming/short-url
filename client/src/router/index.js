import {createRouter,createWebHashHistory} from 'vue-router'
// 接下来导入路由

import index from '../views/index.vue'
const routes =[
    {
        path:'/',   //路径
        component:index      // 对应
    },
]

const router = createRouter({
    //createWebHistory无#
    //该方式需要后端配合，使用重定向
    history:createWebHashHistory(),
    routes
})

//导出
export default router;