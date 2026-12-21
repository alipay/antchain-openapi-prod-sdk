// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ImportIotsuccessExpertResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 专家插件ID
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 乐观修订号，从1开始
    @NameInMap("revision")
    @Validation(required = true)
    public String revision;

    // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
    @NameInMap("availability")
    @Validation(required = true)
    public String availability;

    // 导入或复用的资产映射
    @NameInMap("assets")
    @Validation(required = true)
    public java.util.List<OpenApiExpertImportAssetItem> assets;

    public static ImportIotsuccessExpertResponse build(java.util.Map<String, ?> map) throws Exception {
        ImportIotsuccessExpertResponse self = new ImportIotsuccessExpertResponse();
        return TeaModel.build(map, self);
    }

    public ImportIotsuccessExpertResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ImportIotsuccessExpertResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ImportIotsuccessExpertResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ImportIotsuccessExpertResponse setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public ImportIotsuccessExpertResponse setRevision(String revision) {
        this.revision = revision;
        return this;
    }
    public String getRevision() {
        return this.revision;
    }

    public ImportIotsuccessExpertResponse setAvailability(String availability) {
        this.availability = availability;
        return this;
    }
    public String getAvailability() {
        return this.availability;
    }

    public ImportIotsuccessExpertResponse setAssets(java.util.List<OpenApiExpertImportAssetItem> assets) {
        this.assets = assets;
        return this;
    }
    public java.util.List<OpenApiExpertImportAssetItem> getAssets() {
        return this.assets;
    }

}
