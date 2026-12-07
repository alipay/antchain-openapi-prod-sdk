// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class TurnUsageModelCall extends TeaModel {
    // 模型调用唯一标识，用于对账
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("model_call_id")
    @Validation(required = true)
    public String modelCallId;

    // 模型名
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("model")
    public String model;

    // 调用执行状态：COMPLETED/FAILED/CANCELLED/UNKNOWN，不决定是否计费
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 输入 token
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("input_tokens")
    public Long inputTokens;

    // 输出 token
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("output_tokens")
    public Long outputTokens;

    // token 总量
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("total_tokens")
    public Long totalTokens;

    // 推理 token；未知不返回
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("reasoning_tokens")
    public Long reasoningTokens;

    // 缓存命中 token；未知不返回
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("cached_read_tokens")
    public Long cachedReadTokens;

    // 缓存写入 token；未知不返回
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("cached_write_tokens")
    public Long cachedWriteTokens;

    // 本次模型调用耗时（毫秒）
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("model_duration_ms")
    public Long modelDurationMs;

    public static TurnUsageModelCall build(java.util.Map<String, ?> map) throws Exception {
        TurnUsageModelCall self = new TurnUsageModelCall();
        return TeaModel.build(map, self);
    }

    public TurnUsageModelCall setModelCallId(String modelCallId) {
        this.modelCallId = modelCallId;
        return this;
    }
    public String getModelCallId() {
        return this.modelCallId;
    }

    public TurnUsageModelCall setModel(String model) {
        this.model = model;
        return this;
    }
    public String getModel() {
        return this.model;
    }

    public TurnUsageModelCall setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public TurnUsageModelCall setInputTokens(Long inputTokens) {
        this.inputTokens = inputTokens;
        return this;
    }
    public Long getInputTokens() {
        return this.inputTokens;
    }

    public TurnUsageModelCall setOutputTokens(Long outputTokens) {
        this.outputTokens = outputTokens;
        return this;
    }
    public Long getOutputTokens() {
        return this.outputTokens;
    }

    public TurnUsageModelCall setTotalTokens(Long totalTokens) {
        this.totalTokens = totalTokens;
        return this;
    }
    public Long getTotalTokens() {
        return this.totalTokens;
    }

    public TurnUsageModelCall setReasoningTokens(Long reasoningTokens) {
        this.reasoningTokens = reasoningTokens;
        return this;
    }
    public Long getReasoningTokens() {
        return this.reasoningTokens;
    }

    public TurnUsageModelCall setCachedReadTokens(Long cachedReadTokens) {
        this.cachedReadTokens = cachedReadTokens;
        return this;
    }
    public Long getCachedReadTokens() {
        return this.cachedReadTokens;
    }

    public TurnUsageModelCall setCachedWriteTokens(Long cachedWriteTokens) {
        this.cachedWriteTokens = cachedWriteTokens;
        return this;
    }
    public Long getCachedWriteTokens() {
        return this.cachedWriteTokens;
    }

    public TurnUsageModelCall setModelDurationMs(Long modelDurationMs) {
        this.modelDurationMs = modelDurationMs;
        return this;
    }
    public Long getModelDurationMs() {
        return this.modelDurationMs;
    }

}
