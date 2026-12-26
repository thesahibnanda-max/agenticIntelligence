import type { ReactNode } from 'react'

export const animalKinds = ['cat', 'dog', 'fox', 'capybara', 'red panda', 'duck', 'penguin', 'frog'] as const
export type AnimalKind = (typeof animalKinds)[number]
export type Mood = 'idle' | 'walk' | 'sleep' | 'dig' | 'confused' | 'party' | 'cool'

export const sounds: Record<AnimalKind, string> = { cat: 'Meow!', dog: 'Woof!', fox: 'Ring-ding!', capybara: 'Chill.', 'red panda': 'Squeak!', duck: 'Quack!', penguin: 'Noot!', frog: 'Ribbit!' }

interface Look {
  x: number
  y: number
}

interface PartProps {
  mood: Mood
  look: Look
}

const dark = '#1c0d2e'

function Eye({ x, y, r = 3.2, mood, look }: PartProps & { x: number; y: number; r?: number }) {
  if (mood === 'cool') return null
  if (mood === 'sleep') return <path d={`M${x - r - 0.5} ${y}q${r + 0.5} ${r} ${2 * r + 1} 0`} fill="none" stroke={dark} strokeWidth="1.9" strokeLinecap="round" />
  return (
    <g className="pet-blink" style={{ transformOrigin: `${x}px ${y}px` }}>
      <circle cx={x + look.x * 1.3} cy={y + look.y * 1.1} r={r} fill={dark} />
      <circle cx={x + look.x * 1.3 + r * 0.35} cy={y + look.y * 1.1 - r * 0.4} r={r * 0.34} fill="#fff" />
    </g>
  )
}

function Shades({ x, y, mood, size = 1, arm = 13 }: { x: number; y: number; mood: Mood; size?: number; arm?: number }) {
  if (mood !== 'cool') return null
  return (
    <g>
      <path d={`M${x - 5 * size} ${y - 3}h${-arm}`} stroke={dark} strokeWidth="2.4" strokeLinecap="round" />
      <rect x={x - 7 * size} y={y - 5 * size} width={15 * size} height={9.5 * size} rx={3} fill="url(#shades)" stroke={dark} strokeWidth="1.7" />
      <path d={`M${x - 4 * size} ${y + 1.5 * size}l${4 * size} ${-4.5 * size}`} stroke="#fff" strokeOpacity="0.75" strokeWidth="1.5" strokeLinecap="round" />
    </g>
  )
}

function Legs({ xs, y, height, color, mood, isFar = false, width = 9 }: { xs: number[]; y: number; height: number; color: string; mood: Mood; isFar?: boolean; width?: number }) {
  if (mood === 'sleep') return null
  return xs.map((x, index) => (
    <rect key={x} x={x} y={y} width={width} height={height} rx={width / 2.2} fill={color} className={mood === 'walk' ? ((index + Number(isFar)) % 2 ? 'pet-leg-b' : 'pet-leg-a') : mood === 'dig' && index === xs.length - 1 ? 'pet-dig' : undefined} style={{ transformOrigin: `${x + width / 2}px ${y}px` }} />
  ))
}

interface FourLegs {
  coat: string
  shade: string
  belly: string
  legs?: string
  tail: ReactNode
  ears: ReactNode
  face: (props: PartProps) => ReactNode
  marks?: ReactNode
  rx?: number
  ry?: number
}

function FourLegged({ coat, shade, belly, legs = coat, tail, ears, face, marks, rx = 30, ry = 17, ...part }: FourLegs & PartProps) {
  const { mood } = part
  return (
    <g transform={mood === 'sleep' ? 'translate(0 13)' : undefined}>
      <g className={mood === 'sleep' ? undefined : 'pet-tail'} style={{ transformOrigin: '32px 58px' }}>
        {tail}
      </g>
      <Legs xs={[43, 75]} y={64} height={26} color={shade} mood={mood} isFar />
      <ellipse cx="57" cy="58" rx={rx} ry={ry} fill={coat} />
      <ellipse cx="58" cy={58 + ry * 0.52} rx={rx * 0.72} ry={ry * 0.42} fill={belly} />
      {marks}
      <Legs xs={[33, 66]} y={64} height={26} color={legs} mood={mood} />
      <g className={mood === 'dig' ? 'pet-nod' : undefined} style={{ transformOrigin: '80px 52px' }} transform={mood === 'sleep' ? 'translate(1 12)' : undefined}>
        {ears}
        {face(part)}
      </g>
    </g>
  )
}

function Cat(part: PartProps) {
  return (
    <FourLegged
      {...part}
      coat="#ffab52"
      shade="#dc7f2c"
      belly="#ffe2bd"
      tail={<path d="M31 56C12 58 8 42 15 30c2-4 7-3 6 1" fill="none" stroke="#ffab52" strokeWidth="7.500" strokeLinecap="round" />}
      marks={<path d="M44 42.500l2 9M54 41l1 10M64 42l0 9" stroke="#dc7f2c" strokeWidth="3.600" strokeLinecap="round" />}
      ears={<path d="M75 31L76 11L89 23zM93 22L106 11L107 32z" fill="#ffab52" stroke="#ffab52" strokeWidth="2" strokeLinejoin="round" />}
      face={(props) => (
        <>
          <path d="M78.500 26L79.500 17L85 23zM98 22.500L103.500 17L104 27z" fill="#ff8fa8" />
          <ellipse cx="91" cy="39" rx="19" ry="17" fill="#ffab52" />
          <path d="M86 24l1 6M92 23v7M98 24l-1 6" stroke="#dc7f2c" strokeWidth="2.600" strokeLinecap="round" />
          <ellipse cx="97" cy="46" rx="9.500" ry="6.500" fill="#ffe2bd" />
          <path d="M94.500 42.500h6l-3 3z" fill="#ff5f8a" />
          <path d="M97.500 45.500q-3 4-6 1.500M97.500 45.500q3 4 6 1.500" fill="none" stroke={dark} strokeWidth="1.500" strokeLinecap="round" />
          <path d="M107 43l9-2M107 46.500l9 1" stroke="#ffe2bd" strokeWidth="1.300" strokeLinecap="round" />
          <Eye {...props} x={86} y={37} />
          <Eye {...props} x={102} y={37} />
          <Shades x={102} y={38} mood={props.mood} arm={2} />
          <Shades x={86} y={38} mood={props.mood} arm={6} />
        </>
      )}
    />
  )
}

function Dog(part: PartProps) {
  return (
    <FourLegged
      {...part}
      coat="#e2a871"
      shade="#b87b48"
      belly="#fff0dc"
      tail={<path d="M30 54C20 48 15 38 19 29" fill="none" stroke="#e2a871" strokeWidth="8.500" strokeLinecap="round" />}
      marks={<ellipse cx="49" cy="49" rx="12" ry="8" fill="#a86a3a" />}
      ears={null}
      face={(props) => (
        <>
          <rect x="73" y="20" width="33" height="34" rx="16" fill="#e2a871" />
          <ellipse cx="103" cy="43" rx="13" ry="9" fill="#fff0dc" />
          <ellipse cx="112" cy="38.500" rx="4.600" ry="3.600" fill={dark} />
          <path d="M111 43q-3 6-10 4.500" fill="none" stroke={dark} strokeWidth="1.700" strokeLinecap="round" />
          {props.mood !== 'sleep' && <path d="M101 47.500q1 9 5 6.500q3-2 1.500-8z" fill="#ff5f8a" />}
          <path d="M79 21C67 21 64 34 68 46c2 6 10 5 11-1z" fill="#a86a3a" />
          <Eye {...props} x={96} y={33} r={3.5} />
          <Shades x={98} y={33} mood={props.mood} arm={15} />
        </>
      )}
    />
  )
}

function Fox(part: PartProps) {
  return (
    <FourLegged
      {...part}
      coat="#ff7a3d"
      shade="#7a2f1c"
      legs="#8f3a22"
      belly="#fff1e6"
      ry={15.5}
      tail={
        <>
          <path d="M34 58C22 74 4 66 3 48C2 38 10 32 14 38C18 46 26 46 34 50z" fill="#ff7a3d" />
          <path d="M3 48C2 38 10 32 14 38c1.500 3 3 5 5 6.500C14 47 8 49 3.500 53z" fill="#fff1e6" />
        </>
      }
      ears={
        <>
          <path d="M75 32L74 9L90 24zM92 23L105 9L106 32z" fill="#ff7a3d" stroke="#ff7a3d" strokeWidth="2" strokeLinejoin="round" />
          <path d="M75.500 16L74 9L79.500 14zM100.500 14L105 9L105 16z" fill={dark} stroke={dark} strokeWidth="2" strokeLinejoin="round" />
        </>
      }
      face={(props) => (
        <>
          <path d="M72 34C74 20 106 20 108 34C110 42 118 45 117 48C114 54 98 57 90 55C78 54 71 44 72 34z" fill="#ff7a3d" />
          <path d="M80 45C88 42 96 48 117 47.500C114 54 98 57 90 55C85 54 82 50 80 45z" fill="#fff1e6" />
          <ellipse cx="116" cy="46.500" rx="3.600" ry="3" fill={dark} />
          <Eye {...props} x={86} y={36} />
          <Eye {...props} x={101} y={36} />
          <Shades x={101} y={37} mood={props.mood} arm={1} />
          <Shades x={86} y={37} mood={props.mood} arm={7} />
        </>
      )}
    />
  )
}

function Capybara(part: PartProps) {
  return (
    <FourLegged
      {...part}
      coat="#b9855a"
      shade="#87593a"
      belly="#caa07a"
      rx={35}
      ry={21}
      tail={null}
      ears={<path d="M76 27a5 5 0 0 1 9-3zM88 23a5 5 0 0 1 9 1z" fill="#87593a" stroke="#87593a" strokeWidth="2.500" strokeLinejoin="round" />}
      face={(props) => (
        <>
          <rect x="70" y="23" width="44" height="33" rx="13" fill="#b9855a" />
          <rect x="97" y="31" width="19" height="25" rx="9" fill="#9b6b45" />
          <path d="M107 36h5" stroke={dark} strokeWidth="2.600" strokeLinecap="round" />
          <path d="M106 48q4 2.500 8 0" fill="none" stroke={dark} strokeWidth="1.700" strokeLinecap="round" />
          <circle cx="87" cy="16" r="7" fill="#ffb02e" />
          <path d="M87 9.500q4-4 7-1.500q-3 3.500-7 1.500" fill="#4fc46a" />
          <Eye {...props} x={91} y={35} r={2.7} />
          <Shades x={92} y={35} mood={props.mood} arm={15} />
        </>
      )}
    />
  )
}

function RedPanda(part: PartProps) {
  return (
    <FourLegged
      {...part}
      coat="#d9562f"
      shade="#3a1623"
      legs="#4a1d2a"
      belly="#5b2432"
      tail={
        <>
          <path d="M33 58C16 66 7 54 9 36" fill="none" stroke="#d9562f" strokeWidth="14" strokeLinecap="round" />
          <path d="M33 58C16 66 7 54 9 36" fill="none" stroke="#ffc49a" strokeWidth="14" strokeDasharray="5 8" />
        </>
      }
      ears={
        <>
          <circle cx="76" cy="23" r="7.500" fill="#fff1e6" />
          <circle cx="76.500" cy="24" r="4.500" fill="#4a1d2a" />
          <circle cx="104" cy="23" r="7.500" fill="#fff1e6" />
          <circle cx="103.500" cy="24" r="4.500" fill="#4a1d2a" />
        </>
      }
      face={(props) => (
        <>
          <ellipse cx="90" cy="38" rx="20.500" ry="17.500" fill="#d9562f" />
          <path d="M76 34q4-9 10-5q0 6-4 8zM104 34q-4-9-10-5q0 6 4 8z" fill="#fff1e6" />
          <ellipse cx="77.500" cy="44" rx="6" ry="5" fill="#fff1e6" />
          <ellipse cx="102.500" cy="44" rx="6" ry="5" fill="#fff1e6" />
          <ellipse cx="90" cy="46.500" rx="9" ry="7" fill="#fff1e6" />
          <ellipse cx="90" cy="43" rx="3.500" ry="2.600" fill={dark} />
          <path d="M90 45.500q-2.500 4-5.500 2M90 45.500q2.500 4 5.500 2" fill="none" stroke={dark} strokeWidth="1.500" strokeLinecap="round" />
          <Eye {...props} x={82} y={37} />
          <Eye {...props} x={98} y={37} />
          <Shades x={98} y={37} mood={props.mood} arm={2} />
          <Shades x={82} y={37} mood={props.mood} arm={6} />
        </>
      )}
    />
  )
}

function Duck({ mood, look }: PartProps) {
  const isAsleep = mood === 'sleep'
  return (
    <g transform={isAsleep ? 'translate(0 12)' : undefined}>
      <Legs xs={[52, 64]} y={74} height={16} color="#ff8a2b" mood={mood} width={5} />
      {!isAsleep && <path d="M50 90h11M62 90h11" stroke="#ff8a2b" strokeWidth="4" strokeLinecap="round" />}
      <path d="M22 50C30 58 38 48 58 50C84 52 88 78 58 80C34 81 20 68 22 50z" fill="#ffd84d" />
      <path d="M38 60c12-6 26-2 28 4c-6 10-22 10-28-4z" fill="#f2b51d" className={mood === 'party' ? 'pet-flap' : undefined} style={{ transformOrigin: '64px 62px' }} />
      <g className={mood === 'dig' ? 'pet-nod' : undefined} style={{ transformOrigin: '72px 54px' }} transform={isAsleep ? 'translate(-2 10)' : undefined}>
        <circle cx="78" cy="36" r="17" fill="#ffd84d" />
        <path d="M74 20q2-9 8-8q-3 3-2 8" fill="#ffd84d" />
        <path d="M92 35c8-3 16 0 17 3c-2 6-12 8-18 5z" fill="#ff8a2b" />
        <path d="M94 39.500q7 1.500 14-1" fill="none" stroke="#c95a10" strokeWidth="1.500" strokeLinecap="round" />
        <circle cx="75" cy="43" r="4" fill="#ff9d7a" opacity="0.7" />
        <Eye mood={mood} look={look} x={84} y={32} r={3.4} />
        <Shades x={86} y={32} mood={mood} arm={14} />
      </g>
    </g>
  )
}

function Penguin({ mood, look }: PartProps) {
  const isAsleep = mood === 'sleep'
  return (
    <g transform={isAsleep ? 'translate(0 2)' : undefined}>
      <path d="M44 89h14M62 89h14" stroke="#ff9a2e" strokeWidth="6" strokeLinecap="round" className={mood === 'walk' ? 'pet-waddle' : undefined} style={{ transformOrigin: '60px 89px' }} />
      <g className={mood === 'walk' ? 'pet-waddle' : undefined} style={{ transformOrigin: '60px 88px' }}>
        <path d="M34 50c-8 8-10 18-7 24c4 0 9-6 11-14z" fill="#4e5fa8" className={mood === 'party' ? 'pet-flap' : undefined} style={{ transformOrigin: '36px 50px' }} />
        <path d="M86 50c8 8 10 18 7 24c-4 0-9-6-11-14z" fill="#4e5fa8" className={mood === 'party' || mood === 'dig' ? 'pet-flap' : undefined} style={{ transformOrigin: '84px 50px' }} />
        <path d="M60 12c20 0 28 18 28 42c0 24-10 34-28 34s-28-10-28-34c0-24 8-42 28-42z" fill="#5f72c4" />
        <path d="M60 46c14-3 20 6 20 18c0 14-8 21-20 21s-20-7-20-21c0-12 6-21 20-18z" fill="#fff" />
        <path d="M60 27c5-7 19-6 19 6c0 10-9 14-19 14s-19-4-19-14c0-12 14-13 19-6z" fill="#fff" />
        <path d="M53 38h14l-7 7z" fill="#ff9a2e" stroke="#ff9a2e" strokeWidth="2" strokeLinejoin="round" />
        <circle cx="46" cy="39" r="3.500" fill="#ff8fb0" opacity="0.8" />
        <circle cx="74" cy="39" r="3.500" fill="#ff8fb0" opacity="0.8" />
        <Eye mood={mood} look={look} x={51} y={32} />
        <Eye mood={mood} look={look} x={69} y={32} />
        <Shades x={69} y={32} mood={mood} arm={3} />
        <Shades x={51} y={32} mood={mood} arm={8} />
      </g>
    </g>
  )
}

function Frog({ mood, look }: PartProps) {
  const isAsleep = mood === 'sleep'
  return (
    <g transform={isAsleep ? 'translate(0 4)' : undefined}>
      <g className={mood === 'walk' ? 'pet-hop' : undefined}>
        <path d="M32 72c-14-4-20 10-10 15h18zM88 72c14-4 20 10 10 15h-18z" fill="#3fb866" />
        <path d="M20 88h20M80 88h20M46 89h10M64 89h10" stroke="#3fb866" strokeWidth="5" strokeLinecap="round" />
        <ellipse cx="60" cy="67" rx="32" ry="22" fill="#6be08a" />
        <ellipse cx="60" cy="76" rx="21" ry="11.500" fill="#d6ffd9" />
        <circle cx="42" cy="44" r="12" fill="#6be08a" />
        <circle cx="78" cy="44" r="12" fill="#6be08a" />
        {!isAsleep && mood !== 'cool' && (
          <>
            <circle cx="42" cy="43" r="8" fill="#fff" />
            <circle cx="78" cy="43" r="8" fill="#fff" />
          </>
        )}
        <Eye mood={mood} look={look} x={42} y={43} r={4.2} />
        <Eye mood={mood} look={look} x={78} y={43} r={4.2} />
        <path d="M42 62q18 11 36 0" fill="none" stroke="#1f7a43" strokeWidth="2.600" strokeLinecap="round" />
        <circle cx="38" cy="63" r="4" fill="#ff9db5" opacity="0.8" />
        <circle cx="82" cy="63" r="4" fill="#ff9db5" opacity="0.8" />
        <Shades x={78} y={44} mood={mood} size={1.35} arm={20} />
        <Shades x={42} y={44} mood={mood} size={1.35} arm={4} />
      </g>
    </g>
  )
}

const drawings: Record<AnimalKind, (props: PartProps) => ReactNode> = { cat: Cat, dog: Dog, fox: Fox, capybara: Capybara, 'red panda': RedPanda, duck: Duck, penguin: Penguin, frog: Frog }

const confetti = [
  [16, 20, '#5fe9ff'],
  [34, 8, '#ff2e93'],
  [58, 3, '#ffc65c'],
  [84, 5, '#4fe3a8'],
  [110, 14, '#c44dff'],
  [118, 34, '#ff9a4d'],
] as const

export function Animal({ kind, mood, look = { x: 0, y: 0 } }: { kind: AnimalKind; mood: Mood; look?: Look }) {
  const Drawing = drawings[kind]
  return (
    <svg viewBox="0 0 124 96" aria-hidden className="block h-full overflow-visible">
      <defs>
        <linearGradient id="shades" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#ff2e93" />
          <stop offset="1" stopColor="#5b2bd6" />
        </linearGradient>
      </defs>
      <ellipse cx="60" cy="91" rx="38" ry="4" fill="#000" opacity="0.35" />
      <g className={mood === 'party' ? 'pet-jump' : mood === 'idle' || mood === 'cool' || mood === 'sleep' ? 'pet-breathe' : undefined} style={{ transformOrigin: '60px 90px' }}>
        <Drawing mood={mood} look={look} />
      </g>
      {mood === 'dig' && (
        <g fill="#8a63c2">
          <circle cx="112" cy="84" r="3" className="pet-dirt" />
          <circle cx="106" cy="87" r="2.200" className="pet-dirt pet-late" />
        </g>
      )}
      {mood === 'party' && confetti.map(([x, y, color], index) => <rect key={x} x={x} y={y} width="5" height="5" rx="1" fill={color} className={index % 2 ? 'pet-confetti pet-late' : 'pet-confetti'} style={{ transformOrigin: `${x}px ${y}px` }} />)}
    </svg>
  )
}
