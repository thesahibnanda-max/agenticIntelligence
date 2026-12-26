const buildings = 'M500 188V103h42V188zM547 188V99h28V188zM580 188V118h34V188zM614 188V125h28V188zM644 188V133h34V188zM678 188V123h28V188zM706 188V97h42V188zM750 188V114h28V188zM780 188V132h22V188zM804 188V120h42V188zM848 188V105h34V188zM882 188V108h22V188zM906 188V112h22V188zM928 188V112h34V188zM964 188V138h34V188zM1000 188V107h42V188zM1042 188V108h42V188zM1084 188V135h28V188z'
const windows = [
  ['#5fe9ff', 'M521 110h3v4h-3zM552 116h3v4h-3zM552 126h3v4h-3zM649 140h3v4h-3zM711 144h3v4h-3zM719 144h3v4h-3zM727 144h3v4h-3zM755 121h3v4h-3zM755 131h3v4h-3zM763 121h3v4h-3zM825 137h3v4h-3zM833 147h3v4h-3zM861 142h3v4h-3zM887 125h3v4h-3zM949 119h3v4h-3zM985 145h3v4h-3zM1021 124h3v4h-3zM1029 144h3v4h-3zM1047 115h3v4h-3zM1063 115h3v4h-3zM1071 125h3v4h-3zM1097 142h3v4h-3z'],
  ['#ff5fae', 'M513 140h3v4h-3zM619 142h3v4h-3zM683 140h3v4h-3zM719 104h3v4h-3zM727 104h3v4h-3zM727 124h3v4h-3zM771 121h3v4h-3zM817 127h3v4h-3zM833 127h3v4h-3zM853 122h3v4h-3zM853 132h3v4h-3zM869 132h3v4h-3zM887 115h3v4h-3zM895 135h3v4h-3zM911 129h3v4h-3zM1021 134h3v4h-3zM1063 145h3v4h-3zM1071 145h3v4h-3z'],
  ['#ffc65c', 'M513 110h3v4h-3zM552 106h3v4h-3zM560 106h3v4h-3zM568 126h3v4h-3zM585 145h3v4h-3zM635 132h3v4h-3zM635 142h3v4h-3zM691 140h3v4h-3zM699 130h3v4h-3zM699 140h3v4h-3zM711 134h3v4h-3zM727 114h3v4h-3zM735 114h3v4h-3zM735 144h3v4h-3zM763 131h3v4h-3zM785 139h3v4h-3zM793 139h3v4h-3zM887 135h3v4h-3zM895 115h3v4h-3zM895 145h3v4h-3zM919 149h3v4h-3zM941 139h3v4h-3zM941 149h3v4h-3zM949 129h3v4h-3zM949 139h3v4h-3zM977 145h3v4h-3zM1005 124h3v4h-3zM1005 134h3v4h-3zM1063 125h3v4h-3zM1063 135h3v4h-3zM1071 115h3v4h-3z'],
] as const

export function NightCity() {
  return (
    <svg aria-hidden viewBox="0 0 1100 188" preserveAspectRatio="xMaxYMax slice" className="absolute inset-0 size-full opacity-35 sm:opacity-100">
      <defs>
        <linearGradient id="sun" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#ffe27a" />
          <stop offset="0.5" stopColor="#ff7a59" />
          <stop offset="1" stopColor="#ff2e93" />
        </linearGradient>
        <linearGradient id="fade" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0.52" stopColor="#fff" stopOpacity="0" />
          <stop offset="0.78" stopColor="#fff" />
        </linearGradient>
        <mask id="side">
          <rect width="1100" height="188" fill="url(#fade)" />
        </mask>
        <mask id="stripes">
          <rect width="1100" height="188" fill="#fff" />
          <path d="M880 98h140v2h-140zM880 107h140v3h-140zM880 117h140v4h-140zM880 128h140v5h-140zM880 140h140v6h-140z" fill="#000" />
        </mask>
      </defs>
      <g mask="url(#side)">
        <circle cx="950" cy="102" r="74" fill="#ff2e93" opacity="0.18" />
        <circle cx="950" cy="102" r="56" fill="url(#sun)" mask="url(#stripes)" />
        <path d={buildings} fill="#14082a" />
        {windows.map(([color, path]) => (
          <path key={color} d={path} fill={color} opacity="0.75" />
        ))}
        <rect y="156" width="1100" height="32" fill="#0e0619" />
        <path d="M0 156.500H1100M0 161H1100M0 168H1100M0 178H1100" stroke="#ff2e93" strokeWidth="1" opacity="0.75" />
        <path d="M758 156L158 188M774 156L224 188M790 156L290 188M806 156L356 188M822 156L422 188M838 156L488 188M854 156L554 188M870 156L620 188M886 156L686 188M902 156L752 188M918 156L818 188M934 156L884 188M950 156L950 188M966 156L1016 188M982 156L1082 188M998 156L1148 188M1014 156L1214 188M1030 156L1280 188M1046 156L1346 188M1062 156L1412 188M1078 156L1478 188M1094 156L1544 188M1110 156L1610 188M1126 156L1676 188M1142 156L1742 188" stroke="#ff2e93" strokeWidth="1" opacity="0.6" />
      </g>
    </svg>
  )
}
