export const menuItems = [
    {
        id: 1,
        label: "menuitems.menu.text",
        isTitle: true
    },
    {
        id: 2,
        label: "menuitems.dashboards.text",
        icon: "bx-home-circle",
        link: "/dashboard/siswa",
    },
    {
        id: 7,
        isLayout: true
    },
    {
        id: 8,
        label: "menuitems.apps.text",
        isTitle: true
    },
    {
    id: 9,
    label: "menuitems.rekruitasi.text",
    icon: "bx-user-plus",
    subItems: [
        {
            id: 10,
            label: 'menuitems.rekruitasi.list.rekruitasi-list',
            link: '/rekruitasi/calon-siswa-list',
            parentId: 9
        }
    ]
},
{
    id: 11,
    label: "menuitems.academic.text",
    icon: "bx-book",
    subItems: [
        {
            id: 12,
            label: 'menuitems.academic.list.academic-list',
            link: '/academic/student-list',
            parentId: 11
        }
    ]
},
{
    id: 13,
    label: "menuitems.administrasi.text",
    icon: "bx-file",
    subItems: [
      {
        id: 14,
        label: 'menuitems.administrasi.list.passport-list',
        link: '/administrasi/passport',
        parentId: 13
      },
      {
        id: 15,
        label: 'menuitems.administrasi.list.kartu-keluarga',
        link: '/administration/family-cards',
        parentId: 13
      }
      ,
      {
        id: 16,
        label: 'menuitems.administrasi.list.visa-applications',
        link: '/administration/visa-applications',
        parentId: 13
      }
    ]
},
];
