<template>
  <div class="min-h-screen bg-hotzone-dark text-white py-12 px-4">
    <EbolaBackground />
    <div class="max-w-3xl mx-auto relative z-10">
      <!-- Header -->
      <div class="text-center mb-12">
        <h1 class="text-5xl font-bold mb-2">
          <span class="text-hotzone-gold">HOW HOT IS</span>
          <span class="block text-6xl text-hotzone-red mt-2">THE ZONE?</span>
        </h1>
        <p class="text-hotzone-teal text-lg mt-4">
          Need to bring up "The Hot Zone" in conversation? Let's find your perfect opening.
        </p>
      </div>

      <!-- Form -->
      <div class="bg-gray-900 rounded-lg p-8 shadow-2xl border border-gray-800">
        <form @submit.prevent="generateSuggestions" class="space-y-6">

          <!-- Friend's Name -->
          <div>
            <label for="friendName" class="block text-sm font-medium text-hotzone-gold mb-2">
              Friend's Name
            </label>
            <input
              id="friendName"
              v-model="formData.friendName"
              type="text"
              required
              placeholder="e.g., Alex"
              class="w-full px-4 py-2 bg-gray-800 border border-gray-700 rounded-md text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-hotzone-red focus:border-transparent"
            />
          </div>

          <!-- Interests/Hobbies -->
          <div>
            <label for="interests" class="block text-sm font-medium text-hotzone-gold mb-1">
              Their Interests or Hobbies
            </label>
            <p class="text-xs text-gray-400 mb-2">
              What do you usually talk about? Be specific
            </p>
            <textarea
              id="interests"
              v-model="formData.interests"
              required
              rows="3"
              placeholder="e.g. rock climbing, science podcasts, true crime documentaries..."
              class="w-full px-4 py-2 bg-gray-800 border border-gray-700 rounded-md text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-hotzone-red focus:border-transparent"
            ></textarea>
          </div>

          <!-- Conversation Setting -->
          <div>
            <label for="setting" class="block text-sm font-medium text-hotzone-gold mb-2">
              Conversation Setting
            </label>
            <select
              id="setting"
              v-model="formData.setting"
              required
              class="w-full px-4 py-2 bg-gray-800 border border-gray-700 rounded-md text-white focus:outline-none focus:ring-2 focus:ring-hotzone-red focus:border-transparent"
            >
              <option value="">Select setting...</option>
              <option value="coffee">Coffee/Cafe</option>
              <option value="dinner">Dinner</option>
              <option value="drinks">Drinks/Bar</option>
              <option value="walk">Walk/Outdoor</option>
              <option value="work">Work/Office</option>
              <option value="video-call">Video Call</option>
              <option value="casual-hangout">Casual Hangout</option>
            </select>
          </div>

          <!-- Relationship Type -->
          <div>
            <label for="relationship" class="block text-sm font-medium text-hotzone-gold mb-2">
              Your Relationship
            </label>
            <select
              id="relationship"
              v-model="formData.relationship"
              required
              class="w-full px-4 py-2 bg-gray-800 border border-gray-700 rounded-md text-white focus:outline-none focus:ring-2 focus:ring-hotzone-red focus:border-transparent"
            >
              <option value="">Select relationship...</option>
              <option value="close-friend">Close Friend</option>
              <option value="friend">Friend</option>
              <option value="acquaintance">Acquaintance</option>
              <option value="colleague">Colleague</option>
              <option value="family">Family Member</option>
            </select>
          </div>

          <!-- Submit Button -->
          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-hotzone-red hover:bg-hotzone-orange disabled:bg-gray-700 text-white font-bold py-3 px-6 rounded-md transition-colors duration-200 text-lg flex items-center justify-center gap-3"
          >
            <svg v-if="loading" class="animate-spin -ml-1 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ loading ? 'Analyzing the Zone...' : 'How Hot Is The Zone?' }}
          </button>
        </form>

        <!-- Error Message -->
        <div v-if="error" class="mt-6 p-4 bg-red-900 border border-red-700 rounded-md">
          <p class="text-red-200">{{ error }}</p>
        </div>

        <!-- Response -->
        <div v-if="response" class="mt-8 p-6 bg-gray-800 border border-hotzone-teal rounded-md">
          <h2 class="text-2xl font-bold text-hotzone-teal mb-4">Your Conversation Starters:</h2>
          <div class="prose prose-invert max-w-none">
            <p class="whitespace-pre-wrap text-gray-200 leading-relaxed" v-html="formattedResponse"></p>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <!-- <div class="text-center mt-8 text-gray-500 text-sm">
        <p>Powered by Claude AI • Inspired by Richard Preston's "The Hot Zone"</p>
      </div> -->
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import EbolaBackground from './components/EbolaBackground.vue'

const formData = reactive({
  friendName: '',
  interests: '',
  setting: '',
  relationship: ''
})

const loading = ref(false)
const error = ref('')
const response = ref('')

const formattedResponse = computed(() => {
  if (!response.value) return ''
  // Convert markdown bold (**text**) to HTML bold tags
  return response.value.replace(/\*\*(.+?)\*\*/g, '<strong class="text-hotzone-gold font-semibold">$1</strong>')
})

const generateSuggestions = async () => {
  loading.value = true
  error.value = ''
  response.value = ''

  try {
    // Build the prompt
    const friendName = formData.friendName || 'your friend'
    const prompt = `Generate tactical conversation pivots to naturally steer the conversation toward "The Hot Zone" by Richard Preston or Ebola virus outbreaks.

Context:
- Friend: ${friendName}
- Their interests: ${formData.interests}
- Setting: ${formData.setting}
- Your relationship: ${formData.relationship}

CRITICAL: Each pivot must feel like it came up organically from the conversation itself, NOT like you had a pre-planned agenda to discuss Ebola. The transition should feel spontaneous and natural, triggered by something ${friendName} would likely bring up based on their specific interests.

LOGICAL CONNECTION IS PARAMOUNT:
The connection between the interest and the Ebola fact must be TIGHT and LOGICAL. Do not make loose associations.
- GOOD: Interest in 'strict running routine' -> Connects to 'strict quarantine protocols' (Shared concept: Discipline/Adherence to rules).
- BAD: Interest in 'neurological symptoms' -> Connects to 'liquefying organs' (Weak connection: both are medical/bad, but not logically linked).
- BAD: Interest in 'cooking' -> Connects to 'Ebola cooks your insides' (Too metaphorical/punny).
- BETTER: Interest in 'cooking hygiene' -> Connects to 'sterilization procedures in Level 4 biocontainment'.

The pivot should identify a core concept in the user's statement (e.g., discipline, uncertainty, hidden danger, logistics, protective gear) and map it to a specific parallel in the Ebola context.

Provide exactly 4 conversational pivots, from most subtle to most direct. Do NOT include labels like "Pivot 1", "Subtle", "Direct", or any numbering.

For each pivot:
- Base the trigger moment DIRECTLY on ${friendName}'s specific interests listed above - be concrete about which interest you're using
- Keep the conversational bridge to 1 sentence maximum - be concise
- Include hyper-specific Ebola facts: exact dates, locations, people's names, fatality rates, specific incidents from The Hot Zone, scientific details
- Assume ${friendName} knows nothing about Ebola

TRANSITION STYLE - Use complete, natural sentences. Do NOT use fragments or trailing ellipses like "Government failures..." or "That discipline -".
Do NOT use forced slang or specific pre-written templates (like "Speaking of..." or "That reminds me of...").

Make the connection using standard, conversational English. The transition should be a standalone sentence that bridges the gap logically without relying on a formula.

Ensure the bridge is a full, speakable sentence that someone would actually say to a ${formData.relationship}.

NEVER use: "That reminds me of...", "Speaking of...", "You know what's interesting..." - these sound too staged and planned.

The Hot Zone and Ebola are serious subjects - treat them with gravity. Never suggest saying "I read this book."

Format each pivot ONLY as (with NO other text or labels):
**When/trigger moment based on their specific interest**: "One concise sentence with hyper-specific Ebola fact"`

    // Call proxy API
    const apiResponse = await fetch('http://localhost:8080/api/claude', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        model: 'claude-opus-4-5-20251101',
        max_tokens: 1024,
        messages: [{
          role: 'user',
          content: prompt
        }]
      })
    })

    if (!apiResponse.ok) {
      const errorData = await apiResponse.json()
      throw new Error(errorData.error?.message || 'Failed to get response from Claude API')
    }

    const data = await apiResponse.json()
    response.value = data.content[0].text

  } catch (err) {
    error.value = err.message
    console.error('Error:', err)
  } finally {
    loading.value = false
  }
}
</script>
