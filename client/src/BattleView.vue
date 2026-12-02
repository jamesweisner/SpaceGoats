<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import BattleCard from './BattleCard.vue'
import { WEAPONS, type Battle, type Weapon } from './net'

// battle: the battle you are in, or null. The view is open exactly while it isn't null.
const props = defineProps<{ battle: Battle | null }>()
const emit = defineEmits<{ attack: [weapon: Weapon, target: number]; retreat: [] }>()

const dialog = ref<HTMLDialogElement>()
watch(
  () => props.battle !== null,
  (inBattle) => {
    if (inBattle && !dialog.value?.open) dialog.value?.showModal()
    if (!inBattle && dialog.value?.open) dialog.value.close()
  },
  { flush: 'post' },
)

// The enemy you'll attack. Falls back to the first one when yours is defeated.
const chosen = ref<number>()
const target = computed(() => {
  const ids = props.battle?.enemies.map((e) => e.id as number) ?? []
  return chosen.value !== undefined && ids.includes(chosen.value) ? chosen.value : ids[0]
})

// Closing the dialog yourself (✕, Escape or the backdrop) is a retreat. When
// the server ends the battle, battle is already null, so there is nothing to tell it.
function onClose() {
  if (props.battle) emit('retreat')
}

// Clicks on the backdrop land on the dialog itself; clicks inside land on its contents.
function onClick(e: MouseEvent) {
  if (e.target === dialog.value) dialog.value.close()
}
</script>

<template>
  <dialog ref="dialog" class="battle-view" @click="onClick" @close="onClose">
    <header>
      <h1>Battle</h1>
      <button class="close" aria-label="Retreat" @click="dialog?.close()">✕</button>
    </header>
    <div v-if="battle" class="sides">
      <section>
        <h2>Enemies</h2>
        <button
          v-for="e in battle.enemies"
          :key="e.id"
          class="target"
          :aria-pressed="e.id === target"
          @click="chosen = e.id as number"
        >
          <BattleCard :combatant="e" :selected="e.id === target" />
        </button>
      </section>
      <section>
        <h2>Players</h2>
        <BattleCard v-for="p in battle.players" :key="p.id" :combatant="p" />
      </section>
    </div>
    <footer>
      <button
        v-for="w in WEAPONS"
        :key="w"
        class="weapon"
        :disabled="target === undefined"
        @click="emit('attack', w, target!)"
      >
        {{ w }}
      </button>
    </footer>
  </dialog>
</template>

<style scoped>
.battle-view {
  width: min(560px, calc(100vw - 32px));
  max-height: calc(100vh - 32px);
  box-sizing: border-box;
  padding: 16px;
  color: #ddd;
  background: #1b1b1b;
  border: 1px solid #555;
  border-radius: 6px;
}
.battle-view::backdrop {
  background: rgb(0 0 0 / 60%);
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
h1 {
  margin: 0;
  font-size: 18px;
}
.close {
  padding: 4px 8px;
  font: inherit;
  color: #aaa;
  background: none;
  border: none;
  cursor: pointer;
}
.close:hover {
  color: #eee;
}
/* Enemies on the left, players on the right, split down the middle. */
.sides {
  display: grid;
  grid-template-columns: 1fr 1fr;
  margin-top: 8px;
}
section {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  padding: 0 8px;
}
section:first-child {
  padding-left: 0;
  border-right: 1px solid #444;
}
section:last-child {
  padding-right: 0;
}
h2 {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: #888;
}
.target {
  display: block;
  padding: 0;
  font: inherit;
  color: inherit;
  text-align: left;
  background: none;
  border: none;
  cursor: pointer;
}
footer {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}
.weapon {
  flex: 1;
  padding: 8px 4px;
  font: inherit;
  font-size: 14px;
  color: #eee;
  background: #2a2a2a;
  border: 1px solid #555;
  border-radius: 4px;
  cursor: pointer;
}
.weapon:hover:not(:disabled) {
  background: #363636;
}
.weapon:disabled {
  color: #777;
  cursor: default;
}
</style>
