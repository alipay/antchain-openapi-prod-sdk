// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class TurnUsageTotal extends TeaModel {
    // 输入 token 合计
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("input_tokens")
    @Validation(required = true)
    public Long inputTokens;

    // 输出 token 合计
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("output_tokens")
    @Validation(required = true)
    public Long outputTokens;

    // token 总量合计
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("total_tokens")
    @Validation(required = true)
    public Long totalTokens;

    // 推理 token；口径未知时不返回，不代表 0
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("reasoning_tokens")
    public Long reasoningTokens;

    // 缓存命中 token；口径未知时不返回
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("cached_read_tokens")
    public Long cachedReadTokens;

    // 缓存写入 token；口径未知时不返回
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("cached_write_tokens")
    public Long cachedWriteTokens;

    public static TurnUsageTotal build(java.util.Map<String, ?> map) throws Exception {
        TurnUsageTotal self = new TurnUsageTotal();
        return TeaModel.build(map, self);
    }

    public TurnUsageTotal setInputTokens(Long inputTokens) {
        this.inputTokens = inputTokens;
        return this;
    }
    public Long getInputTokens() {
        return this.inputTokens;
    }

    public TurnUsageTotal setOutputTokens(Long outputTokens) {
        this.outputTokens = outputTokens;
        return this;
    }
    public Long getOutputTokens() {
        return this.outputTokens;
    }

    public TurnUsageTotal setTotalTokens(Long totalTokens) {
        this.totalTokens = totalTokens;
        return this;
    }
    public Long getTotalTokens() {
        return this.totalTokens;
    }

    public TurnUsageTotal setReasoningTokens(Long reasoningTokens) {
        this.reasoningTokens = reasoningTokens;
        return this;
    }
    public Long getReasoningTokens() {
        return this.reasoningTokens;
    }

    public TurnUsageTotal setCachedReadTokens(Long cachedReadTokens) {
        this.cachedReadTokens = cachedReadTokens;
        return this;
    }
    public Long getCachedReadTokens() {
        return this.cachedReadTokens;
    }

    public TurnUsageTotal setCachedWriteTokens(Long cachedWriteTokens) {
        this.cachedWriteTokens = cachedWriteTokens;
        return this;
    }
    public Long getCachedWriteTokens() {
        return this.cachedWriteTokens;
    }

}
