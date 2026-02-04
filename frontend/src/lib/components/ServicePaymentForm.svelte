<script lang="ts">
    import { Save, Send, Upload } from "lucide-svelte";

    let {
        jwt,
        onSubmit,
    }: { jwt: string; onSubmit: (status: string, data: any) => void } =
        $props();

    // Recipient Info
    let payeeName = $state("");
    let idNumber = $state("");
    let email = $state("");
    let registeredAddress = $state("");

    // Service Content
    let serviceReason = $state("");
    let servicePeriodStart = $state(new Date().toISOString().split("T")[0]);
    let servicePeriodEnd = $state(new Date().toISOString().split("T")[0]);
    let amount = $state(0);

    // Bank Info
    let bankName = $state("");
    let bankAccount = $state("");

    // Documents
    let idFrontImage = $state("");
    let idBackImage = $state("");
    let bankBookImage = $state("");

    let loading = $state(false);
    let error = $state("");

    const banks = [
        "臺灣銀行",
        "土地銀行",
        "合作金庫",
        "第一銀行",
        "華南銀行",
        "彰化銀行",
        "上海商銀",
        "台北富邦",
        "國泰世華",
        "兆豐銀行",
        "台新銀行",
        "永豐銀行",
        "玉山銀行",
        "中國信託",
        "郵局",
        "其他",
    ];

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

    function handleFileUpload(
        field: "idFront" | "idBack" | "bankBook",
        event: Event,
    ) {
        const file = (event.target as HTMLInputElement).files?.[0];
        if (file) {
            if (field === "idFront") idFrontImage = file.name;
            else if (field === "idBack") idBackImage = file.name;
            else bankBookImage = file.name;
        }
    }

    async function handleSubmit(status: string) {
        loading = true;
        error = "";

        if (!payeeName || !idNumber || !email || !amount) {
            error = "請填寫所有必填欄位";
            loading = false;
            return;
        }

        const data = {
            type: "service",
            payee: payeeName,
            description: serviceReason,
            amount,
            serviceDetails: {
                idNumber,
                email,
                registeredAddress,
                servicePeriodStart,
                servicePeriodEnd,
                bankName,
                bankAccount,
                idFrontImage: idFrontImage || null,
                idBackImage: idBackImage || null,
                bankBookImage: bankBookImage || null,
            },
            status,
        };

        onSubmit(status, data);
        loading = false;
    }
</script>

<div class="space-y-6">
    <!-- Header -->
    <div class="border-b border-[#eee8d5] pb-4">
        <h1 class="text-2xl font-bold text-[#2c5282]">個人勞務</h1>
        <p class="text-[#93a1a1] text-sm mt-1">
            支付專業服務、稿費、講座或勞務報酬費用。
        </p>
    </div>

    <!-- Recipient Info Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">收款人基本資料</h2>
        </div>

        <div class="grid grid-cols-2 gap-6">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    姓名 <span class="text-red-500">*</span>
                </label>
                <input
                    type="text"
                    bind:value={payeeName}
                    placeholder="請輸入全名"
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    身分證字號 <span class="text-red-500">*</span>
                </label>
                <input
                    type="text"
                    bind:value={idNumber}
                    placeholder="例如：A123456789"
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    電子信箱 <span class="text-red-500">*</span>
                </label>
                <input
                    type="email"
                    bind:value={email}
                    placeholder="example@email.com"
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    戶籍地址 <span class="text-red-500">*</span>
                </label>
                <input
                    type="text"
                    bind:value={registeredAddress}
                    placeholder="請輸入完整地址"
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
        </div>
    </div>

    <!-- Service Content Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">勞務內容與金額</h2>
        </div>

        <div class="mb-4">
            <label class="block text-sm font-medium text-[#657b83] mb-1">
                勞務事由 <span class="text-red-500">*</span>
            </label>
            <textarea
                bind:value={serviceReason}
                rows="3"
                placeholder="例如：1月份專業顧問工作、特定課程講師費用"
                class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
            ></textarea>
        </div>

        <div class="grid grid-cols-3 gap-6">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    勞務期間 (起) <span class="text-red-500">*</span>
                </label>
                <input
                    type="date"
                    bind:value={servicePeriodStart}
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    勞務期間 (迄) <span class="text-red-500">*</span>
                </label>
                <input
                    type="date"
                    bind:value={servicePeriodEnd}
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    應付金額 <span class="text-red-500">*</span>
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
    </div>

    <!-- Bank Info Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">匯款帳戶</h2>
        </div>

        <div class="grid grid-cols-2 gap-6">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    銀行 <span class="text-red-500">*</span>
                </label>
                <select
                    bind:value={bankName}
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                >
                    <option value="">==請選擇銀行==</option>
                    {#each banks as bank}
                        <option value={bank}>{bank}</option>
                    {/each}
                </select>
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-1">
                    銀行帳號 <span class="text-red-500">*</span>
                </label>
                <input
                    type="text"
                    bind:value={bankAccount}
                    placeholder="例如：123456789012"
                    class="w-full px-4 py-2.5 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#2c5282]"
                />
            </div>
        </div>
    </div>

    <!-- Document Upload Section -->
    <div class="bg-white border border-[#eee8d5] rounded-xl p-6 shadow-sm">
        <div class="flex items-center space-x-2 mb-4">
            <div class="w-1 h-6 bg-[#2c5282] rounded"></div>
            <h2 class="text-lg font-semibold text-[#586e75]">
                身份證明與存摺影本
            </h2>
        </div>

        <div class="grid grid-cols-3 gap-6">
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-2">
                    身分證正面 <span class="text-red-500">*</span>
                </label>
                <label
                    class="flex flex-col items-center justify-center h-32 border-2 border-dashed border-[#eee8d5] rounded-lg cursor-pointer hover:border-[#2c5282] transition-colors {idFrontImage
                        ? 'bg-green-50 border-green-300'
                        : ''}"
                >
                    <Upload size={24} class="text-[#93a1a1] mb-1" />
                    <span class="text-xs text-[#657b83]">
                        {idFrontImage || "點擊上傳"}
                    </span>
                    <input
                        type="file"
                        class="hidden"
                        accept="image/*"
                        onchange={(e) => handleFileUpload("idFront", e)}
                    />
                </label>
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-2">
                    身分證反面 <span class="text-red-500">*</span>
                </label>
                <label
                    class="flex flex-col items-center justify-center h-32 border-2 border-dashed border-[#eee8d5] rounded-lg cursor-pointer hover:border-[#2c5282] transition-colors {idBackImage
                        ? 'bg-green-50 border-green-300'
                        : ''}"
                >
                    <Upload size={24} class="text-[#93a1a1] mb-1" />
                    <span class="text-xs text-[#657b83]">
                        {idBackImage || "點擊上傳"}
                    </span>
                    <input
                        type="file"
                        class="hidden"
                        accept="image/*"
                        onchange={(e) => handleFileUpload("idBack", e)}
                    />
                </label>
            </div>
            <div>
                <label class="block text-sm font-medium text-[#657b83] mb-2">
                    銀行存摺正面 <span class="text-red-500">*</span>
                </label>
                <label
                    class="flex flex-col items-center justify-center h-32 border-2 border-dashed border-[#eee8d5] rounded-lg cursor-pointer hover:border-[#2c5282] transition-colors {bankBookImage
                        ? 'bg-green-50 border-green-300'
                        : ''}"
                >
                    <Upload size={24} class="text-[#93a1a1] mb-1" />
                    <span class="text-xs text-[#657b83]">
                        {bankBookImage || "點擊上傳"}
                    </span>
                    <input
                        type="file"
                        class="hidden"
                        accept="image/*"
                        onchange={(e) => handleFileUpload("bankBook", e)}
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
