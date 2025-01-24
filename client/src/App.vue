<template>
  <!-- 这里会渲染当前路由对应的组件,有了下面这个才可以开始渲染组件 -->   
  <router-view></router-view>
</template>

<script >
    export default{
        name:'App'
    }
</script>

<style >
    #app{
        width: 100%;
        height: 100vh;
        overflow:hidden
    }
</style>

