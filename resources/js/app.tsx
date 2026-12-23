import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} - Authelia Admin` : 'Authelia Admin'),
    progress: {
        color: '#4f46e5',
    },
});
