/**
 * Centralized Framer Motion spring configuration registry.
 * All animations in the application import from here — never inline spring configs.
 *
 * Design philosophy (Emil Kowalski editorial aesthetic):
 * - Deliberate, not playful
 * - Stiffness moderate (200–500), damping high (22–35) to avoid overshoot
 * - Mass above 1.0 only for heavy hero entrance
 */

export const springs = {
  /** Page transitions — slow, editorial-paced */
  page: { type: 'spring' as const, stiffness: 300, damping: 30, mass: 1 },
  /** Feed card enter/exit — snappy but not bouncy */
  card: { type: 'spring' as const, stiffness: 280, damping: 28, mass: 1 },
  /** Vote button tap — tight, immediate feedback */
  vote: { type: 'spring' as const, stiffness: 500, damping: 22, mass: 0.8 },
  /** Modal/dialog open — slightly springy without overshooting */
  modal: { type: 'spring' as const, stiffness: 400, damping: 32, mass: 0.9 },
  /** Card hover lift — barely perceptible */
  hover: { type: 'spring' as const, stiffness: 350, damping: 28, mass: 1 },
  /** Hero card enter — slower, heavier, magazine-weight feel */
  hero: { type: 'spring' as const, stiffness: 200, damping: 24, mass: 1.2 },
  /** Dropdown open — quick with crisp origin scale */
  dropdown: { type: 'spring' as const, stiffness: 450, damping: 35, mass: 0.8 },
  /** Sheet (mobile nav) slide */
  sheet: { type: 'spring' as const, stiffness: 260, damping: 28, mass: 1 },
  /** Toast notification enter */
  toast: { type: 'spring' as const, stiffness: 500, damping: 30, mass: 0.8 },
} as const

/**
 * Stagger container variant for feed lists.
 * Apply to the wrapper `<motion.div>`.
 */
export const feedListVariants = {
  hidden: {},
  visible: {
    transition: { staggerChildren: 0.04, delayChildren: 0.1 },
  },
}

/**
 * Individual feed item variant.
 * Apply to each `<motion.div>` wrapping a PostCard or HeroCard.
 */
export const feedItemVariants = {
  hidden: { opacity: 0, y: 16 },
  visible: {
    opacity: 1,
    y: 0,
    transition: springs.card,
  },
}
