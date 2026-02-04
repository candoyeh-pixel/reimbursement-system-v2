<script lang="ts">
    import { Save, Send, Search, Upload, FileText } from "lucide-svelte";

    interface Vendor {
        id: string;
        name: string;
        bankCode: string | null;
        bankAccount: string | null;
    }

    let {
        jwt,
        vendors,
        onSubmit,
    }: {
        jwt: string;
        vendors: Vendor[];
        onSubmit: (status: string, data: any) => void;
    } = $props();

    let vendorId = $state("");
    let selectedVendor = $state<Vendor | null>(null);
    let vendorSearch = $state("");
    let showVendorDropdown = $state(false);

    let expenseCategory = $state("");
    let amount = $state(0);
    let transactionContent = $state("");
    let payerNotes = $state("");

    let invoiceStatus = $state<"obtained" | "not_yet" | "unable">("obtained");
    let invoiceNumber = $state("");
    let invoiceDate = $state("");
    let invoiceFile = $state("");

    let loading = $state(false);
    let error = $state("");

    const expenseCategories = [
        "辦公設備",
        "軟體服務",
        "行銷廣告",
        "顧問諮詢",
        "維護保養",
        "租金",
        "水電瓦斯",
        "其他",
    ];

    function filterVendors() {
        if (!vendorSearch) return vendors;
        return vendors.filter((v) =>
            v.name.toLowerCase().includes(vendorSearch.toLowerCase()),
        );
    }

    function formatAmount(val: number | string) {
        if (val === undefined || val === null || val === "") return "";
        const numeric =
            typeof val === "string" ? parseFloat(val.replace(/,/g, "")) : val;
        if (isNaN(numeric)) return "";
        return new Intl.NumberFormat("en-US").format(Math.abs(numeric));
    }

    function handleAmountInput(e: Event) {
        const input = e.target as HTMLInputElement;
        const rawValue = input.value.replace(/[^0-9]/g, "");
        const numericValue = rawValue === "" ? 0 : parseInt(rawValue, 10);
        amount = numericValue;
        input.value =
            rawValue === ""
                ? ""
                : new Intl.NumberFormat("en-US").format(numericValue);
    }

    function selectVendor(vendor: Vendor) {
        selectedVendor = vendor;
        vendorId = vendor.id;
        vendorSearch = vendor.name;
        showVendorDropdown = false;
    }

    async function handleSubmit(status: string) {
        loading = true;
        error = "";

        if (!vendorId) {
            error = "請選擇廠商";
            loading = false;
            return;
        }

        const data = {
            type: "vendor",
            vendorId,
            payee: selectedVendor?.name || "",
            description: transactionContent,
            amount,
            paymentDetails: {
                expenseCategory,
                transactionContent,
                payerNotes: payerNotes || null,
                invoiceStatus,
                invoiceNumber:
                    invoiceStatus === "obtained" ? invoiceNumber : null,
                invoiceDate: invoiceStatus === "obtained" ? invoiceDate : null,
                invoiceFile: invoiceFile || null,
            },
            status,
        };

        onSubmit(status, data);
        loading = false;
    }

    function handleFileUpload(event: Event) {
        const file = (event.target as HTMLInputElement).files?.[0];
        if (file) {
            invoiceFile = file.name;
        }
    }
</script>

<div class="space-y-6 w-[730px] mx-auto">
    <!-- Header -->
    <div class="border-b border-[#eee8d5] pb-4">
        <h1 class="text-2xl font-bold text-[#2c5282]">廠商請款</h1>
        <p class="text-[#93a1a1] text-sm mt-1">
            請填寫付款對象、金額及相關憑證資料。
        </p>
    </div>

    <!-- Payment Target Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">付款對象</h2>
        </div>

        <div class="grid grid-cols-2 gap-6">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    廠商名稱 <span class="text-red-500">*</span>
                </label>
                <div class="relative">
                    <Search
                        size={16}
                        class="absolute left-3 top-1/2 -translate-y-1/2 text-[#93a1a1]"
                    />
                    <input
                        type="text"
                        bind:value={vendorSearch}
                        onfocus={() => (showVendorDropdown = true)}
                        placeholder="搜尋廠商..."
                        class="w-full pl-10 pr-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                    />
                    {#if showVendorDropdown && filterVendors().length > 0}
                        <div
                            class="absolute z-10 w-full mt-1 bg-white border border-[#eee8d5] rounded-lg shadow-lg max-h-48 overflow-y-auto"
                        >
                            {#each filterVendors() as vendor}
                                <button
                                    onclick={() => selectVendor(vendor)}
                                    class="w-full px-4 py-2 text-left hover:bg-[#fdf6e3] transition-colors text-sm"
                                >
                                    {vendor.name}
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    付款帳號
                    <FileText size={14} class="inline ml-1 text-[#93a1a1]" />
                </label>
                <input
                    type="text"
                    value={selectedVendor?.bankAccount || "請先選擇廠商"}
                    readonly
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg bg-gray-50 text-[#93a1a1]"
                />
                <p class="text-xs text-[#93a1a1] mt-1">
                    請先選擇廠商以顯示帳號
                </p>
            </div>
        </div>
    </div>

    <!-- Payment Content Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">付款內容</h2>
        </div>

        <div class="grid grid-cols-2 gap-6 mb-4">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    費用類別 <span class="text-red-500">*</span>
                </label>
                <select
                    bind:value={expenseCategory}
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                >
                    <option value="">請選擇費用類別</option>
                    {#each expenseCategories as cat}
                        <option value={cat}>{cat}</option>
                    {/each}
                </select>
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    請款金額 <span class="text-red-500">*</span>
                </label>
                <div class="relative">
                    <span
                        class="absolute left-3 top-1/2 -translate-y-1/2 text-[#93a1a1]"
                        >NT$</span
                    >
                    <input
                        type="text"
                        value={formatAmount(amount)}
                        oninput={handleAmountInput}
                        class="w-full pl-12 pr-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282] text-right"
                        placeholder="0"
                    />
                </div>
            </div>
        </div>

        <div class="mb-4">
            <label class="block text-sm font-medium text-[#657b83] mb-1">
                交易內容 <span class="text-red-500">*</span>
                <FileText size={14} class="inline ml-1 text-[#93a1a1]" />
            </label>
            <textarea
                bind:value={transactionContent}
                rows="3"
                placeholder="例如：12月份伺服器託管費用、辦公室文具採購"
                class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
            ></textarea>
        </div>

        <div>
            <label class="block text-sm font-medium text-[#657b83] mb-1">
                付款人備註
            </label>
            <input
                type="text"
                bind:value={payerNotes}
                maxlength="10"
                placeholder="選填：顯示於對方銀行存摺，限 10 字內"
                class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
            />
            <p class="text-xs text-[#93a1a1] text-right mt-1">
                {payerNotes.length}/10
            </p>
        </div>
    </div>

    <!-- Evidence Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">憑證與附件</h2>
        </div>

        <div class="grid grid-cols-2 gap-6">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-2">
                    發票號碼 / 無法提供原因 <span class="text-red-500">*</span>
                </label>

                <div class="flex space-x-2 mb-3">
                    <button
                        onclick={() => (invoiceStatus = "obtained")}
                        class="px-4 py-2 rounded-full text-sm font-medium transition-colors {invoiceStatus ===
                        'obtained'
                            ? 'bg-[#5a67d8] text-white'
                            : 'bg-[#eee8d5] text-[#657b83] hover:bg-[#ddd8c5]'}"
                    >
                        已取得發票
                    </button>
                    <button
                        onclick={() => (invoiceStatus = "not_yet")}
                        class="px-4 py-2 rounded-full text-sm font-medium transition-colors {invoiceStatus ===
                        'not_yet'
                            ? 'bg-[#5a67d8] text-white'
                            : 'bg-[#eee8d5] text-[#657b83] hover:bg-[#ddd8c5]'}"
                    >
                        未取得(候補)
                    </button>
                    <button
                        onclick={() => (invoiceStatus = "unable")}
                        class="px-4 py-2 rounded-full text-sm font-medium transition-colors {invoiceStatus ===
                        'unable'
                            ? 'bg-[#5a67d8] text-white'
                            : 'bg-[#eee8d5] text-[#657b83] hover:bg-[#ddd8c5]'}"
                    >
                        無法取得
                    </button>
                </div>

                {#if invoiceStatus === "obtained"}
                    <input
                        type="text"
                        bind:value={invoiceNumber}
                        placeholder="請輸入發票號碼"
                        class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282] mb-3"
                    />

                    <label
                        class="block text-sm font-medium text-[#657b83] mb-1"
                    >
                        發票日期 <span class="text-red-500">*</span>
                    </label>
                    <input
                        type="date"
                        bind:value={invoiceDate}
                        class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                    />
                {/if}
            </div>

            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    憑證上傳 <span class="text-red-500">*</span>
                </label>
                <label
                    class="flex flex-col items-center justify-center h-40 border-2 border-dashed border-[#eee8d5] rounded-lg cursor-pointer hover:border-[#2c5282] transition-colors {invoiceFile
                        ? 'bg-green-50 border-green-300'
                        : ''}"
                >
                    <Upload size={32} class="text-[#93a1a1] mb-2" />
                    <span class="text-sm text-[#657b83]">
                        {invoiceFile || "點擊或拖曳上傳附件"}
                    </span>
                    <span class="text-xs text-[#93a1a1] mt-1">
                        JPEG, PNG, PDF (最大 10MB)
                    </span>
                    <input
                        type="file"
                        class="hidden"
                        accept="image/*,application/pdf"
                        onchange={handleFileUpload}
                    />
                </label>
            </div>
        </div>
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
            取消離開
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
                提交申請並送出
            </button>
        </div>
    </div>
</div>
