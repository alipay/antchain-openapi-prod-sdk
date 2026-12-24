// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class UnbindIotxDevicesResponse extends TeaModel {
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

    // string	UNBOUND
    @NameInMap("state")
    public String state;

    // 解绑后的绑定版本号（原版本 +1）
    @NameInMap("binding_version")
    public String bindingVersion;

    public static UnbindIotxDevicesResponse build(java.util.Map<String, ?> map) throws Exception {
        UnbindIotxDevicesResponse self = new UnbindIotxDevicesResponse();
        return TeaModel.build(map, self);
    }

    public UnbindIotxDevicesResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public UnbindIotxDevicesResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public UnbindIotxDevicesResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public UnbindIotxDevicesResponse setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public UnbindIotxDevicesResponse setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public UnbindIotxDevicesResponse setState(String state) {
        this.state = state;
        return this;
    }
    public String getState() {
        return this.state;
    }

    public UnbindIotxDevicesResponse setBindingVersion(String bindingVersion) {
        this.bindingVersion = bindingVersion;
        return this;
    }
    public String getBindingVersion() {
        return this.bindingVersion;
    }

}
