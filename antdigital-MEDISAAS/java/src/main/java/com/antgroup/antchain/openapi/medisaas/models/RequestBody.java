// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.medisaas.models;

import com.aliyun.tea.*;

public class RequestBody extends TeaModel {
    // 模型名
    /**
     * <strong>example:</strong>
     * <p>DTMedicus-LLM</p>
     */
    @NameInMap("model")
    @Validation(required = true)
    public String model;

    // 对话消息数组，至少 1 条
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("messages")
    @Validation(required = true)
    public java.util.List<Messages> messages;

    // true=SSE 逐行流式；false/缺省=整包单帧
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("stream")
    public Boolean stream;

    // 采样温度
    /**
     * <strong>example:</strong>
     * <p>0.7</p>
     */
    @NameInMap("temperature")
    public Long temperature;

    // 最大生成 token 数
    /**
     * <strong>example:</strong>
     * <p>200</p>
     */
    @NameInMap("max_tokens")
    public Long maxTokens;

    // 核采样参数
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("top_p")
    public Long topP;

    // 停止词列表
    /**
     * <strong>example:</strong>
     * <p>null</p>
     */
    @NameInMap("stop")
    public String stop;

    public static RequestBody build(java.util.Map<String, ?> map) throws Exception {
        RequestBody self = new RequestBody();
        return TeaModel.build(map, self);
    }

    public RequestBody setModel(String model) {
        this.model = model;
        return this;
    }
    public String getModel() {
        return this.model;
    }

    public RequestBody setMessages(java.util.List<Messages> messages) {
        this.messages = messages;
        return this;
    }
    public java.util.List<Messages> getMessages() {
        return this.messages;
    }

    public RequestBody setStream(Boolean stream) {
        this.stream = stream;
        return this;
    }
    public Boolean getStream() {
        return this.stream;
    }

    public RequestBody setTemperature(Long temperature) {
        this.temperature = temperature;
        return this;
    }
    public Long getTemperature() {
        return this.temperature;
    }

    public RequestBody setMaxTokens(Long maxTokens) {
        this.maxTokens = maxTokens;
        return this;
    }
    public Long getMaxTokens() {
        return this.maxTokens;
    }

    public RequestBody setTopP(Long topP) {
        this.topP = topP;
        return this;
    }
    public Long getTopP() {
        return this.topP;
    }

    public RequestBody setStop(String stop) {
        this.stop = stop;
        return this;
    }
    public String getStop() {
        return this.stop;
    }

}
