// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 合同印章
    public class ContractSeal : TeaModel {
        // 印章别名
        /// <summary>
        /// <b>Example:</b>
        /// <para>红色四方形印章</para>
        /// </summary>
        [NameInMap("alias")]
        [Validation(Required=false)]
        public string Alias { get; set; }

        // 印章创建时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1556161219000</para>
        /// </summary>
        [NameInMap("create_date")]
        [Validation(Required=false)]
        public long? CreateDate { get; set; }

        // 默认印章标识
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("default_flag")]
        [Validation(Required=false)]
        public bool? DefaultFlag { get; set; }

        // 印章fileKey
        /// <summary>
        /// <b>Example:</b>
        /// <para>$fbd1d433-9f8f-4439-b184-7eb75861b31f$1759125409</para>
        /// </summary>
        [NameInMap("file_key")]
        [Validation(Required=false)]
        public string FileKey { get; set; }

        // 印章高度
        /// <summary>
        /// <b>Example:</b>
        /// <para>100</para>
        /// </summary>
        [NameInMap("height")]
        [Validation(Required=false)]
        public long? Height { get; set; }

        // 印章宽度
        /// <summary>
        /// <b>Example:</b>
        /// <para>100</para>
        /// </summary>
        [NameInMap("width")]
        [Validation(Required=false)]
        public long? Width { get; set; }

        // 印章id
        /// <summary>
        /// <b>Example:</b>
        /// <para>bcd7ffd9-5caf-4342-bd1c-02257229ccd5</para>
        /// </summary>
        [NameInMap("seal_id")]
        [Validation(Required=false)]
        public string SealId { get; set; }

        // 印章类型，1-机构模板章，2-个人模板章，3-自定义印章，4-手绘章
        /// <summary>
        /// <b>Example:</b>
        /// <para>2</para>
        /// </summary>
        [NameInMap("seal_type")]
        [Validation(Required=false)]
        public long? SealType { get; set; }

        // 印章下载地址, 有效时间1小时
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://esignoss.oss-cn-hangzhou.aliyuncs.com/seal-service/18bcc4c7-91">https://esignoss.oss-cn-hangzhou.aliyuncs.com/seal-service/18bcc4c7-91</a></para>
        /// </summary>
        [NameInMap("url")]
        [Validation(Required=false)]
        public string Url { get; set; }

        // 印章业务类型，CANCELLATION-作废章，COMMON-其它
        /// <summary>
        /// <b>Example:</b>
        /// <para>COMMON</para>
        /// </summary>
        [NameInMap("seal_biz_type")]
        [Validation(Required=false)]
        public string SealBizType { get; set; }

    }

}
