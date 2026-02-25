<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { fetchPayments, type Payment } from '../services/payments'
// @ts-ignore
import Navbar from '@/components/Navbar.vue'
import Card from '@/components/ui/card/Card.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import { ScrollText, SquareCheckBig, XCircle } from 'lucide-vue-next'
import { formatRupiah, formatDate } from '@/lib/format'
import Skeleton from '@/components/ui/skeleton/Skeleton.vue'

type StatusFilter = '' | 'completed' | 'processing' | 'failed'

const payments = ref<Payment[]>([])
const allPayments = ref<Payment[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const activeFilter = ref<StatusFilter>('')

const filters: { label: string; value: StatusFilter }[] = [
    { label: 'All', value: '' },
    { label: 'Completed', value: 'completed' },
    { label: 'Processing', value: 'processing' },
    { label: 'Failed', value: 'failed' },
]

const summary = computed(() => {
    const total = allPayments.value.length
    const success = allPayments.value.filter((p) => p.status === 'completed').length
    const failed = allPayments.value.filter((p) => p.status === 'failed').length
    return { total, success, failed }
})

const delay = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

async function loadSummary() {
    allPayments.value = await fetchPayments()
}

async function loadPayments(status?: string) {
    loading.value = true
    error.value = null
    try {
        const [data] = await Promise.all([
            fetchPayments(status || undefined),
            delay(1000),
        ])
        payments.value = data
    } catch (err: any) {
        error.value = err?.message || 'Failed to load payments'
    } finally {
        loading.value = false
    }
}

function setFilter(status: StatusFilter) {
    activeFilter.value = status
    loadPayments(status)
}

onMounted(() => {
    loadSummary()
    loadPayments()
})
</script>

<template>
    <div class="min-h-screen bg-gray-50">
        <Navbar />

        <div class="max-w-6xl mx-auto px-4 py-8">
            <!-- Summary Widgets -->
            <div class="grid grid-cols-1 md:grid-cols-3 gap-5 mb-5">
                <Card class="p-5 rounded-4xl hover:shadow-lg transition-shadow">
                    <div class="flex justify-between items-center">
                        <div class="space-y-5">
                            <ScrollText class="w-10 h-10 text-amber-500/60" />
                            <CardTitle class="text-xl text-gray-600">Total Payments</CardTitle>
                        </div>
                        <Skeleton v-if="loading" class="h-10 w-16" />
                        <h2 v-else class="text-4xl font-medium text-amber-500">{{ summary.total }}</h2>
                    </div>
                </Card>
                <Card class="p-5 rounded-4xl hover:shadow-lg transition-shadow">
                    <div class="flex justify-between items-center">
                        <div class="space-y-5">
                            <SquareCheckBig class="w-10 h-10 text-green-600/60" />
                            <CardTitle class="text-xl text-gray-600">Successful Payments</CardTitle>
                        </div>
                        <Skeleton v-if="loading" class="h-10 w-16" />
                        <h2 v-else class="text-4xl font-medium text-green-600">{{ summary.success }}</h2>
                    </div>
                </Card>
                <Card class="p-5 rounded-4xl hover:shadow-lg transition-shadow">
                    <div class="flex justify-between items-center">
                        <div class="space-y-5">
                            <div>
                                <XCircle class="w-10 h-10 text-red-500/60" />
                            </div>
                            <CardTitle class="text-xl text-gray-600">Failed Payments</CardTitle>
                        </div>
                        <Skeleton v-if="loading" class="h-10 w-16" />
                        <h2 v-else class="text-4xl font-medium text-red-500">{{ summary.failed }}</h2>
                    </div>
                </Card>
            </div>

            <!-- Payments Table -->
            <div class="bg-white rounded-lg shadow overflow-hidden">
                <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between gap-4">
                    <h2 class="text-lg font-semibold text-gray-900">Recent Payments</h2>

                    <!-- Status Filter Tabs -->
                    <div class="flex gap-2">
                        <button v-for="f in filters" :key="f.value" @click="setFilter(f.value)" :class="[
                            'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                            activeFilter === f.value
                                ? 'bg-gray-900 text-white'
                                : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                        ]">
                            {{ f.label }}
                        </button>
                    </div>
                </div>

                <div v-if="loading" class="overflow-x-auto">
                    <table class="w-full">
                        <thead class="bg-gray-100 border-b border-gray-200">
                            <tr>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    ID</th>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Merchant</th>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Date</th>
                                <th
                                    class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Amount</th>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Status</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-200">
                            <tr v-for="i in 5" :key="i" class="hover:bg-gray-50">
                                <td class="px-6 py-4">
                                    <Skeleton class="h-4 w-8" />
                                </td>
                                <td class="px-6 py-4">
                                    <Skeleton class="h-4 w-28" />
                                </td>
                                <td class="px-6 py-4">
                                    <Skeleton class="h-4 w-24" />
                                </td>
                                <td class="px-6 py-4 flex justify-end">
                                    <Skeleton class="h-4 w-24" />
                                </td>
                                <td class="px-6 py-4">
                                    <Skeleton class="h-5 w-20 rounded-full" />
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <div v-else-if="error" class="px-6 py-8">
                    <p class="text-red-600">{{ error }}</p>
                </div>

                <div v-else-if="payments.length === 0" class="px-6 py-8 text-center text-gray-500">
                    No payments found
                </div>

                <div v-else class="overflow-x-auto">
                    <table class="w-full">
                        <thead class="bg-gray-100 border-b border-gray-200">
                            <tr>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    ID</th>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Merchant</th>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Date</th>
                                <th
                                    class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Amount</th>
                                <th
                                    class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                    Status</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-200">
                            <tr v-for="payment in payments" :key="payment.id" class="hover:bg-gray-50 transition">
                                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">{{ payment.id
                                    }}</td>
                                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700">{{ payment.merchant }}
                                </td>
                                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700">{{
                                    formatDate(payment.created_at) }}</td>
                                <td class="px-6 py-4 whitespace-nowrap text-sm font-semibold text-right text-gray-900">
                                    {{ formatRupiah(payment.amount) }}</td>
                                <td class="px-6 py-4 whitespace-nowrap text-sm">
                                    <span v-if="payment.status === 'completed'"
                                        class="px-3 py-1 inline-flex text-xs leading-5 font-semibold rounded-full bg-green-100 text-green-800">
                                        Completed
                                    </span>
                                    <span v-else-if="payment.status === 'processing'"
                                        class="px-3 py-1 inline-flex text-xs leading-5 font-semibold rounded-full bg-yellow-100 text-yellow-800">
                                        Processing
                                    </span>
                                    <span v-else
                                        class="px-3 py-1 inline-flex text-xs leading-5 font-semibold rounded-full bg-red-100 text-red-800">
                                        Failed
                                    </span>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped></style>
