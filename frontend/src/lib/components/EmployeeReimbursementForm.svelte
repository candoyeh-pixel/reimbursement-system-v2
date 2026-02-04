<script lang="ts">
    import { Save, Send, Plus, Trash2, Upload, Calendar } from "lucide-svelte";

    interface ExpenseItem {
        id: string;
        date: string;
        category: string;
        description: string;
        amount: number;
        invoiceNumber: string;
        fileUrl: string;
        noReceipt: boolean;
    }

    let {
        jwt,
        onSubmit,
    }: { jwt: string; onSubmit: (status: string, data: any) => void } =
        $props();

    let items = $state<ExpenseItem[]>([
        {
            id: crypto.randomUUID(),
            date: new Date().toISOString().split("T")[0],
            category: "",
            description: "",
            amount: 0,
            invoiceNumber: "",
            fileUrl: "",
            noReceipt: false,
        },
    ]);

    let loading = $state(false);
    let error = $state("");

    const categories = [
        "交通費",
        "差旅費",
        "交際費",
        "餐費",
        "辦公用品",
        "通訊費",
        "郵電費",
        "雜支",
        "其他",
    ];

    function formatAmount(val: number | string) {
        if (val === undefined || val === null || val === "") return "";
        const numeric =
            typeof val === "string" ? parseFloat(val.replace(/,/g, "")) : val;
        if (isNaN(numeric)) return "";
        return new Intl.NumberFormat("en-US").format(Math.abs(numeric));
    }

    function handleAmountInput(e: Event, index: number) {
        const input = e.target as HTMLInputElement;
        const rawValue = input.value.replace(/[^0-9]/g, ""); // Only digits
        const numericValue = rawValue === "" ? 0 : parseInt(rawValue, 10);
        items[index].amount = numericValue;
        // Immediate visual update for the input field
        input.value =
            rawValue === ""
                ? ""
                : new Intl.NumberFormat("en-US").format(numericValue);
    }

    function getTotalAmount() {
        return items.reduce((sum, item) => sum + (item.amount || 0), 0);
    }

    function addItem() {
        items = [
            ...items,
            {
                id: crypto.randomUUID(),
                date: new Date().toISOString().split("T")[0],
                category: "",
                description: "",
                amount: 0,
                invoiceNumber: "",
                fileUrl: "",
                noReceipt: false,
            },
        ];
    }

    function removeItem(index: number) {
        if (items.length > 1) {
            items = items.filter((_, i) => i !== index);
        }
    }

    function handleFileUpload(index: number, event: Event) {
        const file = (event.target as HTMLInputElement).files?.[0];
        if (file) {
            // For now, just store the file name. In production, upload to server.
            items[index].fileUrl = file.name;
        }
    }

    async function handleSubmit(status: string) {
        loading = true;
        error = "";

        const data = {
            type: "employee",
            payee: "", // Will be set from user context
            date: new Date().toISOString(),
            description: items.map((i) => i.description).join(", "),
            amount: getTotalAmount(),
            lineItems: items.map((item) => ({
                date: item.date + "T00:00:00Z",
                category: item.category,
                description: item.description,
                amount: item.amount,
                invoiceNumber: item.invoiceNumber || null,
                fileUrl: item.fileUrl || null,
                noReceipt: item.noReceipt,
            })),
            status,
        };

        onSubmit(status, data);
        loading = false;
    }
</script>

<div class="space-y-6">
    <!-- Header -->
    <div class="border-b border-[#eee8d5] pb-4">
        <h1 class="text-2xl font-bold text-[#2c5282]">員工報銷</h1>
        <p class="text-[#93a1a1] text-sm mt-1">
            適用於交通費、差旅費、交際費等代墊款項報銷。
        </p>
    </div>

    <!-- Expense Items Card -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-4 shadow-sm">
        <div class="flex items-center justify-between mb-4 w-[1004px] mx-auto">
            <div>
                <div class="flex items-center space-x-2">
                    <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
                    <h2 class="text-lg font-semibold text-[#586e75]">
                        費用明細
                    </h2>
                </div>
                <p class="text-xs text-[#93a1a1] mt-1 ml-3">
                    請逐筆填寫報銷項目並上傳憑證
                </p>
            </div>
            <div class="text-right">
                <p class="text-xs text-[#93a1a1]">總計金額</p>
                <p class="text-2xl font-bold text-[#2c5282]">
                    NT$ {formatAmount(getTotalAmount())}
                </p>
            </div>
        </div>

        <!-- Table Header -->
        <div
            class="grid grid-cols-[140px_120px_180px_120px_120px_100px_70px_30px] gap-3 text-xs font-medium text-[#657b83] uppercase tracking-wider mb-2 px-4 w-[1004px] mx-auto"
        >
            <div class="text-center">日期</div>
            <div class="text-center">費用類別</div>
            <div class="text-center">費用說明</div>
            <div class="text-center">金額</div>
            <div class="text-center">發票號碼</div>
            <div class="text-center">憑證</div>
            <div class="text-center">無憑證</div>
            <div></div>
        </div>

        <!-- Expense Rows -->
        <div class="space-y-3">
            {#each items as item, i}
                <div
                    class="grid grid-cols-[140px_120px_180px_120px_120px_100px_70px_30px] gap-3 items-center p-3 bg-[#fdf6e3]/30 rounded-lg border border-[#eee8d5] w-[1004px] mx-auto"
                >
                    <div>
                        <input
                            type="date"
                            bind:value={item.date}
                            class="w-full px-2 py-1.5 text-sm border border-[#eee8d5] rounded-md focus:ring-2 focus:ring-[#2c5282] focus:border-transparent"
                        />
                    </div>
                    <div>
                        <select
                            bind:value={item.category}
                            class="w-full px-2 py-1.5 text-sm border border-[#eee8d5] rounded-md focus:ring-2 focus:ring-[#2c5282]"
                        >
                            <option value="">請選擇</option>
                            {#each categories as cat}
                                <option value={cat}>{cat}</option>
                            {/each}
                        </select>
                    </div>
                    <div>
                        <input
                            type="text"
                            bind:value={item.description}
                            placeholder="說明"
                            class="w-full px-2 py-1.5 text-sm border border-[#eee8d5] rounded-md focus:ring-2 focus:ring-[#2c5282]"
                        />
                    </div>
                    <div>
                        <div class="relative">
                            <span
                                class="absolute left-2 top-1/2 -translate-y-1/2 text-xs text-[#93a1a1]"
                                >NT$</span
                            >
                            <input
                                type="text"
                                value={formatAmount(item.amount)}
                                oninput={(e) => handleAmountInput(e, i)}
                                class="w-full pl-8 pr-2 py-1.5 text-sm border border-[#eee8d5] rounded-md focus:ring-2 focus:ring-[#2c5282] text-right"
                                placeholder="0"
                            />
                        </div>
                    </div>
                    <div>
                        <input
                            type="text"
                            bind:value={item.invoiceNumber}
                            placeholder="發票號碼"
                            disabled={item.noReceipt}
                            class="w-full px-2 py-1.5 text-sm border border-[#eee8d5] rounded-md focus:ring-2 focus:ring-[#2c5282] disabled:bg-gray-100 disabled:text-gray-400"
                        />
                    </div>
                    <div class="flex justify-center">
                        <label
                            class="flex items-center justify-center w-full px-2 py-1.5 text-xs border border-[#eee8d5] rounded-md cursor-pointer hover:bg-[#eee8d5]/50 transition-colors {item.fileUrl
                                ? 'bg-green-50 border-green-300 text-green-700'
                                : 'text-[#2c5282]'}"
                        >
                            <Upload size={14} class="mr-1" />
                            <span>{item.fileUrl ? "已上傳" : "上傳"}</span>
                            <input
                                type="file"
                                class="hidden"
                                accept="image/*,application/pdf"
                                onchange={(e) => handleFileUpload(i, e)}
                                disabled={item.noReceipt}
                            />
                        </label>
                    </div>
                    <div class="flex justify-center">
                        <input
                            type="checkbox"
                            bind:checked={item.noReceipt}
                            class="w-4 h-4 text-[#2c5282] border-[#eee8d5] rounded focus:ring-[#2c5282]"
                        />
                    </div>
                    <div class="flex justify-end">
                        {#if items.length > 1}
                            <button
                                onclick={() => removeItem(i)}
                                class="p-1 text-[#dc322f] hover:bg-[#dc322f]/10 rounded transition-colors"
                            >
                                <Trash2 size={16} />
                            </button>
                        {/if}
                    </div>
                </div>
            {/each}
        </div>

        <!-- Add Item Button -->
        <button
            onclick={addItem}
            class="w-[1004px] mx-auto mt-4 py-3 border-2 border-dashed border-[#eee8d5] rounded-lg text-[#657b83] hover:border-[#2c5282] hover:text-[#2c5282] transition-colors flex items-center justify-center"
        >
            <Plus size={18} class="mr-2" />
            新增一筆費用
        </button>
    </div>

    {#if error}
        <div
            class="p-4 bg-red-50 border border-red-200 text-red-600 rounded-lg text-sm"
        >
            {error}
        </div>
    {/if}

    <!-- Action Buttons -->
    <div
        class="flex items-center justify-between pt-4 border-t border-[#eee8d5]"
    >
        <a
            href="/claims"
            class="text-[#657b83] hover:text-[#586e75] transition-colors"
        >
            取消
        </a>
        <div class="flex items-center space-x-3">
            <button
                onclick={() => handleSubmit("draft")}
                disabled={loading}
                class="px-6 py-2.5 border border-[#eee8d5] text-[#657b83] rounded-lg hover:bg-[#fdf6e3] transition-colors disabled:opacity-50 flex items-center"
            >
                <Save size={18} class="mr-2" />
                儲存草稿
            </button>
            <button
                onclick={() => handleSubmit("pending_manager")}
                disabled={loading}
                class="px-6 py-2.5 bg-[#5a67d8] text-white rounded-lg hover:bg-[#4c51bf] transition-colors shadow-sm disabled:opacity-50 flex items-center"
            >
                <Send size={18} class="mr-2" />
                提交申請
            </button>
        </div>
    </div>
</div>
