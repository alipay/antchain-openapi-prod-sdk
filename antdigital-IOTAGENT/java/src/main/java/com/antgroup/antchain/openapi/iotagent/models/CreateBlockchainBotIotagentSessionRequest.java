// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class CreateBlockchainBotIotagentSessionRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 智能体ID；设备模式可省略，由 client_id 权威绑定解析唯一 Agent；存量模式保留必传；显式传入须与解析结果一致（I-0152）
    @NameInMap("agent_id")
    public String agentId;

    // 用户ID；可省略；设备模式未传时由服务端分配会话级匿名身份并保存；后续从 Session 继承（I-0152）
    @NameInMap("user_id")
    public String userId;

    // 设备标识（如 MAC/IMEI）；设备模式主入口：按权威绑定解析 Agent/业务实例；存量模式为可选绑定校验（I-0152）
    @NameInMap("client_id")
    public String clientId;

    // 实例ID；设备绑定归属唯一时可省略，歧义时须补传；显式传入须与归属一致否则拒绝（I-0152）
    @NameInMap("instance_id")
    public String instanceId;

    // 客户端类型，可选；支持 DEFAULT_IOA_API（默认）、MOBILE_IOA_API（移动端 H5/App）、WEB_IOA_API（PC 网页端），不传默认走 DEFAULT_IOA_API
    @NameInMap("client_type")
    public String clientType;

    public static CreateBlockchainBotIotagentSessionRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateBlockchainBotIotagentSessionRequest self = new CreateBlockchainBotIotagentSessionRequest();
        return TeaModel.build(map, self);
    }

    public CreateBlockchainBotIotagentSessionRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateBlockchainBotIotagentSessionRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateBlockchainBotIotagentSessionRequest setAgentId(String agentId) {
        this.agentId = agentId;
        return this;
    }
    public String getAgentId() {
        return this.agentId;
    }

    public CreateBlockchainBotIotagentSessionRequest setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

    public CreateBlockchainBotIotagentSessionRequest setClientId(String clientId) {
        this.clientId = clientId;
        return this;
    }
    public String getClientId() {
        return this.clientId;
    }

    public CreateBlockchainBotIotagentSessionRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public CreateBlockchainBotIotagentSessionRequest setClientType(String clientType) {
        this.clientType = clientType;
        return this;
    }
    public String getClientType() {
        return this.clientType;
    }

}
