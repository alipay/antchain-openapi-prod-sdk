// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class QueryBlockchainBotIotxDevicesResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 操作号
    @NameInMap("operation_id")
    public String operationId;

    // 信任设备 ID
    @NameInMap("trust_device_id")
    public String trustDeviceId;

    // BOUND / UNBOUND
    @NameInMap("state")
    public String state;

    // 操作后的绑定版本
    @NameInMap("binding_version")
    public String bindingVersion;

    // array	设备列表，元素为 { trustDeviceId, trustProductKey, deviceName, bindingVersion }
    @NameInMap("devices")
    public java.util.List<BindQueryDevices> devices;

    // 下一页游标；没有更多时为 null
    @NameInMap("next_cursor")
    public String nextCursor;

    public static QueryBlockchainBotIotxDevicesResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryBlockchainBotIotxDevicesResponse self = new QueryBlockchainBotIotxDevicesResponse();
        return TeaModel.build(map, self);
    }

    public QueryBlockchainBotIotxDevicesResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryBlockchainBotIotxDevicesResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryBlockchainBotIotxDevicesResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryBlockchainBotIotxDevicesResponse setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public QueryBlockchainBotIotxDevicesResponse setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public QueryBlockchainBotIotxDevicesResponse setState(String state) {
        this.state = state;
        return this;
    }
    public String getState() {
        return this.state;
    }

    public QueryBlockchainBotIotxDevicesResponse setBindingVersion(String bindingVersion) {
        this.bindingVersion = bindingVersion;
        return this;
    }
    public String getBindingVersion() {
        return this.bindingVersion;
    }

    public QueryBlockchainBotIotxDevicesResponse setDevices(java.util.List<BindQueryDevices> devices) {
        this.devices = devices;
        return this;
    }
    public java.util.List<BindQueryDevices> getDevices() {
        return this.devices;
    }

    public QueryBlockchainBotIotxDevicesResponse setNextCursor(String nextCursor) {
        this.nextCursor = nextCursor;
        return this;
    }
    public String getNextCursor() {
        return this.nextCursor;
    }

}
