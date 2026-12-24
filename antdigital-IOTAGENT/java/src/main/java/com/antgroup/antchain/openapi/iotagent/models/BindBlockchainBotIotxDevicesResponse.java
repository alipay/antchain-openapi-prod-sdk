// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class BindBlockchainBotIotxDevicesResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 本次操作号
    @NameInMap("operation_id")
    public String operationId;

    // 信任设备 ID
    @NameInMap("trust_device_id")
    public String trustDeviceId;

    // BOUND
    @NameInMap("state")
    public String state;

    // 绑定版本号（字符串）
    @NameInMap("binding_version")
    public String bindingVersion;

    public static BindBlockchainBotIotxDevicesResponse build(java.util.Map<String, ?> map) throws Exception {
        BindBlockchainBotIotxDevicesResponse self = new BindBlockchainBotIotxDevicesResponse();
        return TeaModel.build(map, self);
    }

    public BindBlockchainBotIotxDevicesResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public BindBlockchainBotIotxDevicesResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public BindBlockchainBotIotxDevicesResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public BindBlockchainBotIotxDevicesResponse setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BindBlockchainBotIotxDevicesResponse setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BindBlockchainBotIotxDevicesResponse setState(String state) {
        this.state = state;
        return this;
    }
    public String getState() {
        return this.state;
    }

    public BindBlockchainBotIotxDevicesResponse setBindingVersion(String bindingVersion) {
        this.bindingVersion = bindingVersion;
        return this;
    }
    public String getBindingVersion() {
        return this.bindingVersion;
    }

}
