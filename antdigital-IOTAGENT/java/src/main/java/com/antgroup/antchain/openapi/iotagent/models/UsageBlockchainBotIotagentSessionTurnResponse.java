// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UsageBlockchainBotIotagentSessionTurnResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 会话ID
    @NameInMap("session_id")
    public String sessionId;

    // 轮次ID
    @NameInMap("turn_id")
    public String turnId;

    // 结算状态：PENDING（运行中/等待输入/待核实，退避补查）或 FINAL
    @NameInMap("settlement_status")
    public String settlementStatus;

    // 结算凭证号，仅 FINAL 有值；与 Chat 收流帧一致，按此幂等落账
    @NameInMap("usage_id")
    public String usageId;

    // 结算计量是否完整（不表示业务成功），仅 FINAL 有值
    @NameInMap("complete")
    public Boolean complete;

    // Turn 开始至业务终态的墙钟耗时（毫秒），仅 FINAL 有值
    @NameInMap("turn_duration_ms")
    public Long turnDurationMs;

    // 整轮汇总，仅 FINAL 有值
    @NameInMap("total_usage")
    public TurnUsageTotal totalUsage;

    // 逐次模型调用明细，仅 FINAL 有值
    @NameInMap("model_calls")
    public java.util.List<TurnUsageModelCall> modelCalls;

    // 按计费口径分组小计，仅存在不同计费口径时返回
    @NameInMap("usage_by_billing_item")
    public java.util.List<TurnUsageBillingItem> usageByBillingItem;

    public static UsageBlockchainBotIotagentSessionTurnResponse build(java.util.Map<String, ?> map) throws Exception {
        UsageBlockchainBotIotagentSessionTurnResponse self = new UsageBlockchainBotIotagentSessionTurnResponse();
        return TeaModel.build(map, self);
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setSessionId(String sessionId) {
        this.sessionId = sessionId;
        return this;
    }
    public String getSessionId() {
        return this.sessionId;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setTurnId(String turnId) {
        this.turnId = turnId;
        return this;
    }
    public String getTurnId() {
        return this.turnId;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setSettlementStatus(String settlementStatus) {
        this.settlementStatus = settlementStatus;
        return this;
    }
    public String getSettlementStatus() {
        return this.settlementStatus;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setUsageId(String usageId) {
        this.usageId = usageId;
        return this;
    }
    public String getUsageId() {
        return this.usageId;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setComplete(Boolean complete) {
        this.complete = complete;
        return this;
    }
    public Boolean getComplete() {
        return this.complete;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setTurnDurationMs(Long turnDurationMs) {
        this.turnDurationMs = turnDurationMs;
        return this;
    }
    public Long getTurnDurationMs() {
        return this.turnDurationMs;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setTotalUsage(TurnUsageTotal totalUsage) {
        this.totalUsage = totalUsage;
        return this;
    }
    public TurnUsageTotal getTotalUsage() {
        return this.totalUsage;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setModelCalls(java.util.List<TurnUsageModelCall> modelCalls) {
        this.modelCalls = modelCalls;
        return this;
    }
    public java.util.List<TurnUsageModelCall> getModelCalls() {
        return this.modelCalls;
    }

    public UsageBlockchainBotIotagentSessionTurnResponse setUsageByBillingItem(java.util.List<TurnUsageBillingItem> usageByBillingItem) {
        this.usageByBillingItem = usageByBillingItem;
        return this;
    }
    public java.util.List<TurnUsageBillingItem> getUsageByBillingItem() {
        return this.usageByBillingItem;
    }

}
