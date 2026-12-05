import {
    createRouter,
    createWebHistory,
} from 'vue-router'

import Home from '../pages/Home.vue'
import Card from '../pages/Card.vue'

const router = createRouter({
    history: createWebHistory(),

    routes: [
        {
            path: '/',
            name: 'home',
            component: Home,
        },
        {
            path: '/card/:card',
            name: 'card',
            component: Card,
        },
        {
            path: '/card/:card/:note',
            name: 'note',
            component: Card,
        },
    ],
})

export default router