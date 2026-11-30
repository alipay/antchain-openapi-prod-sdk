// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class CreateSilentauthAccountResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 机构账号ID
    @NameInMap("organization_id")
    public String organizationId;

    // 经办人个人账号ID
    @NameInMap("transactor_account_id")
    public String transactorAccountId;

    // true 表示本次新建
    @NameInMap("created")
    public Boolean created;

    public static CreateSilentauthAccountResponse build(java.util.Map<String, ?> map) throws Exception {
        CreateSilentauthAccountResponse self = new CreateSilentauthAccountResponse();
        return TeaModel.build(map, self);
    }

    public CreateSilentauthAccountResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CreateSilentauthAccountResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CreateSilentauthAccountResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CreateSilentauthAccountResponse setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public CreateSilentauthAccountResponse setTransactorAccountId(String transactorAccountId) {
        this.transactorAccountId = transactorAccountId;
        return this;
    }
    public String getTransactorAccountId() {
        return this.transactorAccountId;
    }

    public CreateSilentauthAccountResponse setCreated(Boolean created) {
        this.created = created;
        return this;
    }
    public Boolean getCreated() {
        return this.created;
    }

}
