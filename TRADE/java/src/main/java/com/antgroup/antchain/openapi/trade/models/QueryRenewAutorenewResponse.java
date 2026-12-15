// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.trade.models;

import com.aliyun.tea.*;

public class QueryRenewAutorenewResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 最近一笔续费任务
    @NameInMap("latest_task")
    public RenewTask latestTask;

    public static QueryRenewAutorenewResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryRenewAutorenewResponse self = new QueryRenewAutorenewResponse();
        return TeaModel.build(map, self);
    }

    public QueryRenewAutorenewResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryRenewAutorenewResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryRenewAutorenewResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryRenewAutorenewResponse setLatestTask(RenewTask latestTask) {
        this.latestTask = latestTask;
        return this;
    }
    public RenewTask getLatestTask() {
        return this.latestTask;
    }

}
