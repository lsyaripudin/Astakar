export default [
  {
    path: "/academic/student-list",
    name: "student-list",
    meta: { title: "Daftar Siswa", authRequired: true },
    component: () => import("../views/academic/student-list")
  },
  {
    path: "/academic/student-details",
    name: "student-add",
    meta: { title: "Tambah Siswa", authRequired: true },
    component: () => import("../views/academic/student-details")
  },
  {
    path: "/academic/student-details/:id",
    name: "student-view",
    meta: { title: "Detail Siswa", authRequired: true },
    component: () => import("../views/academic/student-details")
  },
]
