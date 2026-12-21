// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class UploadBlockchainBotIotsuccessExpertImportResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 上传标识
    @NameInMap("upload_id")
    @Validation(required = true)
    public String uploadId;

    // 短期上传地址，只允许写入指定临时对象
    @NameInMap("upload_url")
    @Validation(required = true)
    public String uploadUrl;

    // 地址过期时间（毫秒时间戳字符串）
    @NameInMap("expires_at")
    @Validation(required = true)
    public String expiresAt;

    public static UploadBlockchainBotIotsuccessExpertImportResponse build(java.util.Map<String, ?> map) throws Exception {
        UploadBlockchainBotIotsuccessExpertImportResponse self = new UploadBlockchainBotIotsuccessExpertImportResponse();
        return TeaModel.build(map, self);
    }

    public UploadBlockchainBotIotsuccessExpertImportResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public UploadBlockchainBotIotsuccessExpertImportResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public UploadBlockchainBotIotsuccessExpertImportResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public UploadBlockchainBotIotsuccessExpertImportResponse setUploadId(String uploadId) {
        this.uploadId = uploadId;
        return this;
    }
    public String getUploadId() {
        return this.uploadId;
    }

    public UploadBlockchainBotIotsuccessExpertImportResponse setUploadUrl(String uploadUrl) {
        this.uploadUrl = uploadUrl;
        return this;
    }
    public String getUploadUrl() {
        return this.uploadUrl;
    }

    public UploadBlockchainBotIotsuccessExpertImportResponse setExpiresAt(String expiresAt) {
        this.expiresAt = expiresAt;
        return this;
    }
    public String getExpiresAt() {
        return this.expiresAt;
    }

}
