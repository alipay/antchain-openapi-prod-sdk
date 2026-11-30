// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.friskdescion.models;

import com.aliyun.tea.*;

public class QueryAntdigitalCorlabModelbackSubtenantnameResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 用于判断是否为渠道租户，如果是渠道租户=true，如果是直客则返回false
    @NameInMap("channel_tenant")
    public String channelTenant;

    // 返回的是该渠道租户下的二级租户信息
    @NameInMap("sub_tenant_names")
    public java.util.List<String> subTenantNames;

    public static QueryAntdigitalCorlabModelbackSubtenantnameResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryAntdigitalCorlabModelbackSubtenantnameResponse self = new QueryAntdigitalCorlabModelbackSubtenantnameResponse();
        return TeaModel.build(map, self);
    }

    public QueryAntdigitalCorlabModelbackSubtenantnameResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryAntdigitalCorlabModelbackSubtenantnameResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryAntdigitalCorlabModelbackSubtenantnameResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryAntdigitalCorlabModelbackSubtenantnameResponse setChannelTenant(String channelTenant) {
        this.channelTenant = channelTenant;
        return this;
    }
    public String getChannelTenant() {
        return this.channelTenant;
    }

    public QueryAntdigitalCorlabModelbackSubtenantnameResponse setSubTenantNames(java.util.List<String> subTenantNames) {
        this.subTenantNames = subTenantNames;
        return this;
    }
    public java.util.List<String> getSubTenantNames() {
        return this.subTenantNames;
    }

}
