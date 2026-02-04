<script lang="ts">
    import { Save, Send, Plus, Trash2, ArrowLeft, Upload } from "lucide-svelte";
    import { onMount } from "svelte";

    let { data } = $props();
    const vendors = data.vendors;

    let type = $state("employee");
    let payee = $state(data.user?.name || "");
    let vendorId = $state("");
    let date = $state(new Date().toISOString().split("T")[0]);
    let description = $state("");
    let amount = $state(0);
    let items = $state([{ description: "", amount: 0, category: "其他" }]);
    let loading = $state(false);
    let error = $state("");

    $effect(() => {
        amount = items.reduce((sum, item) => sum + (item.amount || 0), 0);
    });

    function handleTypeChange() {
        if (type === "employee") {
            payee = data.user?.name || "";
            vendorId = "";
        } else if (type === "vendor") {
            payee = "";
            vendorId = "";
        } else if (type === "service") {
            payee = "";
            vendorId = "";
        }
    }

    function addItem() {
        items = [...items, { description: "", amount: 0, category: "其他" }];
    }

    function removeItem(index: number) {
        items = items.filter((_, i) => i !== index);
    }

    async function handleSubmit(status: string) {
        loading = true;
        error = "";

        try {
            const res = await fetch("http://localhost:3001/api/claims", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    Authorization: `Bearer ${data.jwt}`, // JWT comes from server data or locals via layout
                },
                body: JSON.stringify({
                    type,
                    payee,
                    vendorId: vendorId || undefined,
                    date,
                    description,
                    amount,
                    lineItems: items,
                    status,
                }),
            });

            if (res.ok) {
                window.location.href = "/claims";
            } else {
                const result = await res.json();
                error = result.error || "儲存失敗";
            }
        } catch (err) {
            error = "連線失敗";
        } finally {
            loading = false;
        }
    }

    function handleVendorChange(e: Event) {
        const id = (e.target as HTMLSelectElement).value;
        const vendor = vendors.find((v) => v.id === id);
        if (vendor) {
            payee = vendor.name;
            vendorId = vendor.id;
        } else {
            payee = "";
            vendorId = "";
        }
    }

    let filePreview = $state("");
    let fileInput: HTMLInputElement;

    function handleFileSelect(e: Event) {
        const file = (e.target as HTMLInputElement).files?.[0];
        if (file) {
            filePreview = URL.createObjectURL(file);
        }
    }

    function handleDrop(e: DragEvent) {
        e.preventDefault();
        const file = e.dataTransfer?.files?.[0];
        if (file) {
            // Handle file assignment if needed for form submission later
            filePreview = URL.createObjectURL(file);
        }
    }
</script>

<div class="h-screen overflow-hidden flex flex-col lg:flex-row bg-[#fdf6e3]">
    <!-- Left Column: File Preview -->
    <div
        class="w-full lg:w-1/2 p-6 border-r border-[#eee8d5] flex flex-col bg-[#fdf6e3]"
    >
        <div class="flex-none mb-4 flex items-center justify-between">
            <h2 class="text-xl font-bold text-[#586e75] flex items-center">
                <Upload size={20} class="mr-2" />
                憑證預覽
            </h2>
            {#if filePreview}
                <button
                    onclick={() => {
                        filePreview = "";
                        if (fileInput) fileInput.value = "";
                    }}
                    class="text-sm text-[#dc322f] hover:underline"
                >
                    移除
                </button>
            {/if}
        </div>

        <div
            class="flex-1 bg-[#eee8d5]/30 border-2 border-dashed border-[#93a1a1]/50 rounded-2xl flex items-center justify-center relative overflow-hidden group transition-colors hover:border-[#268bd2] hover:bg-[#268bd2]/5"
            ondragover={(e) => e.preventDefault()}
            ondrop={handleDrop}
            role="region"
            aria-label="File Upload Drop Zone"
        >
            {#if filePreview}
                {#if filePreview.startsWith("blob:")}
                    <!-- Check if it's an image roughly by trying to load it as one, or just show iframe/img based on logic. Simplified for now to assume image or show generic file. -->
                    <!-- For simplicity in this demo, we assume images. For PDFs we'd use <embed> or <iframe> -->
                    <object
                        data={filePreview}
                        type="application/pdf"
                        class="w-full h-full object-contain"
                    >
                        <img
                            src={filePreview}
                            alt="Preview"
                            class="w-full h-full object-contain"
                        />
                    </object>
                {/if}
            {:else}
                <div class="text-center p-8 pointer-events-none">
                    <div
                        class="w-16 h-16 bg-[#eee8d5] rounded-full flex items-center justify-center mx-auto mb-4 text-[#93a1a1] group-hover:text-[#268bd2] transition-colors"
                    >
                        <Upload size={32} />
                    </div>
                    <p class="text-[#586e75] font-medium text-lg">
                        拖放檔案至此
                    </p>
                    <p class="text-[#93a1a1] text-sm mt-1">
                        支援 PDF, JPG, PNG
                    </p>
                </div>
                <input
                    type="file"
                    class="absolute inset-0 opacity-0 cursor-pointer"
                    accept="image/*,application/pdf"
                    bind:this={fileInput}
                    onchange={handleFileSelect}
                />
            {/if}
        </div>
    </div>

    <!-- Right Column: Form -->
    <div class="w-full lg:w-1/2 overflow-y-auto bg-white">
        <div class="p-8 max-w-2xl mx-auto">
            <div class="flex items-center space-x-4 mb-8">
                <a
                    href="/claims"
                    class="p-2 hover:bg-[#eee8d5] rounded-full transition-colors text-[#93a1a1]"
                >
                    <ArrowLeft size={24} />
                </a>
                <h1 class="text-3xl font-bold text-[#586e75]">建立新請款單</h1>
            </div>

            <div class="space-y-6">
                <!-- Basic Info -->
                <div
                    class="bg-white p-6 border border-[#eee8d5] rounded-2xl shadow-sm"
                >
                    <h2
                        class="text-lg font-semibold text-[#586e75] mb-4 border-b border-[#eee8d5] pb-2"
                    >
                        基本資訊
                    </h2>
                    <div class="grid grid-cols-1 gap-6">
                        <div>
                            <label
                                class="block text-sm font-medium text-[#657b83] mb-1"
                                >請款類型</label
                            >
                            <select
                                bind:value={type}
                                onchange={handleTypeChange}
                                class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                            >
                                <option value="employee">員工報銷</option>
                                <option value="vendor">廠商付款</option>
                                <option value="service">個人勞務</option>
                            </select>
                        </div>
                        <div>
                            <label
                                class="block text-sm font-medium text-[#657b83] mb-1"
                                >申請日期</label
                            >
                            <input
                                type="date"
                                bind:value={date}
                                class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                            />
                        </div>
                        {#if type === "vendor"}
                            <div>
                                <label
                                    class="block text-sm font-medium text-[#657b83] mb-1"
                                    >選擇供應商</label
                                >
                                <select
                                    onchange={handleVendorChange}
                                    class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                                >
                                    <option value="">-- 請選擇 --</option>
                                    {#each vendors as vendor}
                                        <option value={vendor.id}
                                            >{vendor.name}</option
                                        >
                                    {/each}
                                </select>
                            </div>
                        {/if}
                        <div>
                            <label
                                class="block text-sm font-medium text-[#657b83] mb-1"
                                >付款對象</label
                            >
                            <input
                                type="text"
                                bind:value={payee}
                                readonly={type === "employee" ||
                                    type === "vendor"}
                                placeholder="請輸入付款對象"
                                class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2] {type ===
                                    'employee' || type === 'vendor'
                                    ? 'bg-gray-100 text-gray-500 cursor-not-allowed'
                                    : ''}"
                            />
                        </div>
                        <div>
                            <label
                                class="block text-sm font-medium text-[#657b83] mb-1"
                                >案由/說明</label
                            >
                            <textarea
                                bind:value={description}
                                rows="3"
                                class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                            ></textarea>
                        </div>
                    </div>
                </div>

                <!-- Line Items -->
                <div
                    class="bg-white p-6 border border-[#eee8d5] rounded-2xl shadow-sm"
                >
                    <div
                        class="flex items-center justify-between mb-4 border-b border-[#eee8d5] pb-2"
                    >
                        <h2 class="text-lg font-semibold text-[#586e75]">
                            請款明細
                        </h2>
                        <button
                            onclick={addItem}
                            class="text-sm flex items-center space-x-1 text-[#268bd2] hover:underline"
                        >
                            <Plus size={16} />
                            <span>新增項目</span>
                        </button>
                    </div>
                    <div class="space-y-4">
                        {#each items as item, i}
                            <div
                                class="flex flex-col gap-3 p-4 bg-[#fdf6e3]/30 rounded-lg group border border-[#eee8d5]"
                            >
                                <div class="flex justify-between items-start">
                                    <div class="flex-1 mr-4">
                                        <label
                                            class="block text-xs font-medium text-[#93a1a1] mb-1"
                                            >說明</label
                                        >
                                        <input
                                            type="text"
                                            bind:value={item.description}
                                            class="w-full px-3 py-1.5 border border-[#eee8d5] rounded-md text-sm"
                                        />
                                    </div>
                                    {#if items.length > 1}
                                        <button
                                            onclick={() => removeItem(i)}
                                            class="text-[#dc322f] hover:bg-[#dc322f]/10 p-1 rounded"
                                        >
                                            <Trash2 size={16} />
                                        </button>
                                    {/if}
                                </div>
                                <div class="flex gap-4">
                                    <div class="w-1/2">
                                        <label
                                            class="block text-xs font-medium text-[#93a1a1] mb-1"
                                            >金額</label
                                        >
                                        <input
                                            type="number"
                                            bind:value={item.amount}
                                            class="w-full px-3 py-1.5 border border-[#eee8d5] rounded-md text-sm"
                                        />
                                    </div>
                                    <div class="w-1/2">
                                        <label
                                            class="block text-xs font-medium text-[#93a1a1] mb-1"
                                            >類別</label
                                        >
                                        <select
                                            bind:value={item.category}
                                            class="w-full px-3 py-1.5 border border-[#eee8d5] rounded-md text-sm"
                                        >
                                            <option>餐費</option>
                                            <option>交際費</option>
                                            <option>交通費</option>
                                            <option>辦公用品</option>
                                            <option>其他</option>
                                        </select>
                                    </div>
                                </div>
                            </div>
                        {/each}
                    </div>
                    <div class="mt-6 flex justify-end">
                        <div class="text-right">
                            <p class="text-sm text-[#93a1a1]">總計金額</p>
                            <p class="text-2xl font-bold text-[#586e75]">
                                ${amount.toLocaleString()}
                            </p>
                        </div>
                    </div>
                </div>

                {#if error}
                    <div class="p-4 bg-red-100 text-red-600 rounded-lg text-sm">
                        {error}
                    </div>
                {/if}

                <div
                    class="flex items-center justify-end space-x-4 pt-4 pb-20 lg:pb-0"
                >
                    <button
                        onclick={() => handleSubmit("draft")}
                        disabled={loading}
                        class="px-6 py-2 border border-[#eee8d5] text-[#657b83] rounded-lg hover:bg-[#fdf6e3] transition-colors disabled:opacity-50"
                    >
                        <div class="flex items-center space-x-2">
                            <Save size={18} />
                            <span>儲存草稿</span>
                        </div>
                    </button>
                    <button
                        onclick={() => handleSubmit("pending_approval")}
                        disabled={loading}
                        class="px-8 py-2 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm disabled:opacity-50"
                    >
                        <div class="flex items-center space-x-2">
                            <Send size={18} />
                            <span>提交申請</span>
                        </div>
                    </button>
                </div>
            </div>
        </div>
    </div>
</div>
