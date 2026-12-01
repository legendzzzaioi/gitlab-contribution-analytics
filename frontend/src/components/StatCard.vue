<script setup>
defineProps({
  label: String,
  value: [Number, String],
  suffix: String,
  tone: {
    type: String,
    default: 'blue',
  },
  note: String,
})
</script>

<template>
  <article class="stat-card">
    <div class="stat-label">
      {{ label }}
    </div>

    <div class="stat-value" :class="`tone-${tone}`">
      <span>{{ Number(value || 0).toLocaleString('zh-CN') }}</span>
      <small v-if="suffix">{{ suffix }}</small>
    </div>

    <div class="stat-note">
      {{ note }}
    </div>
  </article>
</template>

<style scoped>
.stat-card {
  min-width: 0;
  min-height: 125px;
  padding: 19px 20px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  background: var(--surface, #fff);
  border: 1px solid var(--line, #e4e9f1);
  border-radius: 12px;
  box-shadow: 0 5px 18px rgba(23, 46, 89, 0.04);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 22px rgba(23, 46, 89, 0.08);
}

.stat-label {
  color: var(--muted, #61708a);
  font-size: 12px;
  font-weight: 700;
}

.stat-value {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin-top: 12px;
  font-family: "DM Mono", monospace;
  font-size: clamp(22px, 2vw, 29px);
  font-weight: 700;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.stat-value small {
  font-family: Manrope, "Microsoft YaHei", sans-serif;
  font-size: 12px;
  font-weight: 500;
}

.stat-value.tone-blue {
  color: var(--brand, #3569ed);
}

.stat-value.tone-green {
  color: var(--green, #178a70);
}

.stat-value.tone-orange {
  color: var(--orange, #d46b36);
}

.stat-value.tone-purple {
  color: var(--purple, #7559d9);
}

.stat-note {
  margin-top: 8px;
  color: var(--muted, #8793a7);
  font-size: 11px;
  line-height: 1.5;
}

@media (max-width: 480px) {
  .stat-card {
    min-height: 112px;
    padding: 15px;
  }
}
</style>
