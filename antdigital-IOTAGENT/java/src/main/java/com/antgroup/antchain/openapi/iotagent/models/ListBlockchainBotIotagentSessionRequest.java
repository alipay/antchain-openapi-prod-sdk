// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotagentSessionRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 智能体ID；设备模式可省略（改传 client_id）；存量模式保留（I-0152）
    @NameInMap("agent_id")
    public String agentId;

    // 用户ID；仅作可选过滤，不作为授权依据（I-0152）
    @NameInMap("user_id")
    public String userId;

    // 设备标识（如 MAC/IMEI）；设备维度查会话列表（I-0152）：返回该设备绑定的会话，不因改绑把历史归到新 Agent
    @NameInMap("client_id")
    public String clientId;

    // 实例ID；设备模式可省略；存量模式保留（I-0152）
    @NameInMap("instance_id")
    public String instanceId;

    // 会话更新时间筛选区间起点（毫秒时间戳，闭区间）；上游按日期加载时传当天 00:00:00.000；与 end_time 可只传其一，不传则该侧不限
    @NameInMap("start_time")
    public Long startTime;

    // 会话更新时间筛选区间终点（毫秒时间戳，闭区间）；上游按日期加载时传当天 23:59:59.999；与 start_time 可只传其一，不传则该侧不限
    @NameInMap("end_time")
    public Long endTime;

    // 当前页
    @NameInMap("page_index")
    @Validation(required = true)
    public Long pageIndex;

    // 页面大小
    @NameInMap("page_size")
    @Validation(required = true)
    public Long pageSize;

    public static ListBlockchainBotIotagentSessionRequest build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotagentSessionRequest self = new ListBlockchainBotIotagentSessionRequest();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotagentSessionRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListBlockchainBotIotagentSessionRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListBlockchainBotIotagentSessionRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public ListBlockchainBotIotagentSessionRequest setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

    public ListBlockchainBotIotagentSessionRequest setClientId(String clientId) {
        this.clientId = clientId;
        return this;
    }
    public String getClientId() {
        return this.clientId;
    }

    public ListBlockchainBotIotagentSessionRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public ListBlockchainBotIotagentSessionRequest setStartTime(Long startTime) {
        this.startTime = startTime;
        return this;
    }
    public Long getStartTime() {
        return this.startTime;
    }

    public ListBlockchainBotIotagentSessionRequest setEndTime(Long endTime) {
        this.endTime = endTime;
        return this;
    }
    public Long getEndTime() {
        return this.endTime;
    }

    public ListBlockchainBotIotagentSessionRequest setPageIndex(Long pageIndex) {
        this.pageIndex = pageIndex;
        return this;
    }
    public Long getPageIndex() {
        return this.pageIndex;
    }

    public ListBlockchainBotIotagentSessionRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

}
