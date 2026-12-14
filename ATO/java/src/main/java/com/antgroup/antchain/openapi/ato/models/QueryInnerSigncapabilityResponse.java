// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class QueryInnerSigncapabilityResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 配置版本
    @NameInMap("config_version")
    public String configVersion;

    // 能力开关列表
    @NameInMap("capabilities")
    public java.util.List<SignCapabilityItem> capabilities;

    // 能力命中原因列表，仅排查用
    @NameInMap("reasons")
    public java.util.List<SignCapabilityReason> reasons;

    public static QueryInnerSigncapabilityResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryInnerSigncapabilityResponse self = new QueryInnerSigncapabilityResponse();
        return TeaModel.build(map, self);
    }

    public QueryInnerSigncapabilityResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryInnerSigncapabilityResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryInnerSigncapabilityResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryInnerSigncapabilityResponse setConfigVersion(String configVersion) {
        this.configVersion = configVersion;
        return this;
    }
    public String getConfigVersion() {
        return this.configVersion;
    }

    public QueryInnerSigncapabilityResponse setCapabilities(java.util.List<SignCapabilityItem> capabilities) {
        this.capabilities = capabilities;
        return this;
    }
    public java.util.List<SignCapabilityItem> getCapabilities() {
        return this.capabilities;
    }

    public QueryInnerSigncapabilityResponse setReasons(java.util.List<SignCapabilityReason> reasons) {
        this.reasons = reasons;
        return this;
    }
    public java.util.List<SignCapabilityReason> getReasons() {
        return this.reasons;
    }

}
