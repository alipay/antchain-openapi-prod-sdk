// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 协商记录
    public class ReplayDetailInfo : TeaModel {
        // 回复人名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>刘*</para>
        /// </summary>
        [NameInMap("replier_name")]
        [Validation(Required=true)]
        public string ReplierName { get; set; }

        // 回复人角色
        // 用户：USER
        // 商家：MERCHANT
        // 系统：SYSTEM
        // 审核小二：AUDITOR
        // 政府单位：GOVERNMENT
        /// <summary>
        /// <b>Example:</b>
        /// <para>USER</para>
        /// </summary>
        [NameInMap("replier_role")]
        [Validation(Required=true)]
        public string ReplierRole { get; set; }

        // 回复时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2020-02-14 14:23:12</para>
        /// </summary>
        [NameInMap("gmt_create")]
        [Validation(Required=true)]
        public string GmtCreate { get; set; }

        // 回复内容
        /// <summary>
        /// <b>Example:</b>
        /// <para>已退款退货给您，物流单号为：12344444</para>
        /// </summary>
        [NameInMap("content")]
        [Validation(Required=true)]
        public string Content { get; set; }

        // 回复图片
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="http://mdn.alipay.com/wsdk/img?fileid=A*ME4GQq2j-5oAAAAAAAAAAAAAAQAAAQ&t=83fed12ef006ebcd8df04dfe79faad6c&bi=openpunsh&ts=0&zoom=original">http://mdn.alipay.com/wsdk/img?fileid=A*ME4GQq2j-5oAAAAAAAAAAAAAAQAAAQ&amp;t=83fed12ef006ebcd8df04dfe79faad6c&amp;bi=openpunsh&amp;ts=0&amp;zoom=original</a></para>
        /// </summary>
        [NameInMap("images")]
        [Validation(Required=true)]
        public List<string> Images { get; set; }

    }

}
